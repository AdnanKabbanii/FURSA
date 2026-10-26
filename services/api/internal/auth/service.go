package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Session lifetimes: a session ends after 7 days without use or 30 days
// after sign-in, whichever comes first. Activity extends the idle window at
// most once per hour to avoid a write on every request.
const (
	IdleTimeout     = 7 * 24 * time.Hour
	AbsoluteTimeout = 30 * 24 * time.Hour
	renewAfter      = time.Hour
	verifyTokenTTL  = 24 * time.Hour
	resetTokenTTL   = time.Hour
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrNoSession          = errors.New("no valid session")
	ErrInvalidEmail       = errors.New("invalid email address")
)

type Service struct {
	Pool   *pgxpool.Pool
	Mailer Mailer
	AppURL string // public web origin used in email links
}

// Principal is the authenticated caller for one request.
type Principal struct {
	UserID        string
	Email         string
	Locale        string
	EmailVerified bool
	SessionID     string
	WorkspaceID   string // active workspace stored on the session; may be empty
}

type SessionInfo struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	UserAgent  string    `json:"user_agent"`
	Current    bool      `json:"current"`
}

func NormalizeEmail(raw string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(e)
	if err != nil || addr.Address != e || len(e) > 254 || !strings.Contains(e[strings.LastIndex(e, "@"):], ".") {
		return "", ErrInvalidEmail
	}
	return e, nil
}

// SignupResult reports whether an account was created. For an email that is
// already registered nothing is created and the owner is notified by email,
// so the HTTP response can stay the same shape for both cases.
type SignupResult struct {
	Created bool
	Token   string
}

func (s *Service) Signup(ctx context.Context, rawEmail, password, locale, ua, ip string) (SignupResult, error) {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return SignupResult{}, err
	}
	if err := CheckPasswordPolicy(password); err != nil {
		return SignupResult{}, err
	}
	if locale != "en" {
		locale = "ar"
	}
	hash, err := HashPassword(password)
	if err != nil {
		return SignupResult{}, err
	}

	var res SignupResult
	var userID, workspaceID, verifyToken string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into users (email, locale) values ($1, $2)
			on conflict (email) do nothing returning id`, email, locale).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // already registered
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into password_credentials (user_id, hash) values ($1, $2)`, userID, hash); err != nil {
			return err
		}
		name := email[:strings.Index(email, "@")]
		if err := tx.QueryRow(ctx, `insert into workspaces (name, owner_user_id) values ($1, $2) returning id`,
			name, userID).Scan(&workspaceID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into memberships (workspace_id, user_id, role) values ($1, $2, 'owner')`, workspaceID, userID); err != nil {
			return err
		}
		if verifyToken, err = issueToken(ctx, tx, userID, "verify_email", verifyTokenTTL); err != nil {
			return err
		}
		if res.Token, err = createSession(ctx, tx, userID, workspaceID, ua, ip); err != nil {
			return err
		}
		res.Created = true
		return audit(ctx, tx, userID, workspaceID, "auth.signup", userID, ip)
	})
	if err != nil {
		return SignupResult{}, err
	}
	if res.Created {
		s.send(ctx, verifyEmailMessage(email, locale, s.link(locale, "verify-email", verifyToken)))
	} else {
		s.send(ctx, alreadyRegisteredMessage(email, s.AppURL))
	}
	return res, nil
}

func (s *Service) Login(ctx context.Context, rawEmail, password, ua, ip string) (string, error) {
	email, err := NormalizeEmail(rawEmail)
	if err != nil || CheckPasswordPolicy(password) != nil {
		BurnPasswordCheck(password)
		return "", ErrInvalidCredentials
	}
	var userID, hash string
	var disabled *time.Time
	err = s.Pool.QueryRow(ctx, `select u.id, coalesce(p.hash, ''), u.disabled_at from users u
		left join password_credentials p on p.user_id = u.id where u.email = $1`, email).Scan(&userID, &hash, &disabled)
	if errors.Is(err, pgx.ErrNoRows) || hash == "" {
		BurnPasswordCheck(password)
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	ok, needsRehash, err := VerifyPassword(password, hash)
	if err != nil || !ok || disabled != nil {
		_ = audit(ctx, s.Pool, userID, "", "auth.login", userID+":failed", ip)
		return "", ErrInvalidCredentials
	}
	if needsRehash {
		if h, err := HashPassword(password); err == nil {
			_, _ = s.Pool.Exec(ctx, `update password_credentials set hash = $2, updated_at = now() where user_id = $1`, userID, h)
		}
	}
	var token string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var workspaceID string
		// Default to the user's own workspace, else any membership.
		err := tx.QueryRow(ctx, `select workspace_id from memberships where user_id = $1
			order by (role = 'owner') desc, created_at limit 1`, userID).Scan(&workspaceID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if token, err = createSession(ctx, tx, userID, workspaceID, ua, ip); err != nil {
			return err
		}
		return audit(ctx, tx, userID, workspaceID, "auth.login", userID, ip)
	})
	return token, err
}

// Authenticate resolves a session token. It never extends a session past its
// absolute expiry.
func (s *Service) Authenticate(ctx context.Context, token string) (*Principal, error) {
	if token == "" {
		return nil, ErrNoSession
	}
	var p Principal
	var verified *time.Time
	var workspaceID *string
	var lastSeen time.Time
	err := s.Pool.QueryRow(ctx, `select s.id, s.user_id, s.workspace_id, s.last_seen_at, u.email, u.locale, u.email_verified_at
		from sessions s join users u on u.id = s.user_id
		where s.token_hash = $1 and s.revoked_at is null and s.expires_at > now() and s.idle_expires_at > now()
		  and u.disabled_at is null`, HashToken(token)).
		Scan(&p.SessionID, &p.UserID, &workspaceID, &lastSeen, &p.Email, &p.Locale, &verified)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoSession
	}
	if err != nil {
		return nil, err
	}
	p.EmailVerified = verified != nil
	if workspaceID != nil {
		p.WorkspaceID = *workspaceID
	}
	if time.Since(lastSeen) > renewAfter {
		_, _ = s.Pool.Exec(ctx, `update sessions set last_seen_at = now(),
			idle_expires_at = least(now() + $2::interval, expires_at) where id = $1`, p.SessionID, pgInterval(IdleTimeout))
	}
	return &p, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, `update sessions set revoked_at = now() where token_hash = $1 and revoked_at is null`, HashToken(token))
	return err
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		userID, err := consumeToken(ctx, tx, token, "verify_email")
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update users set email_verified_at = coalesce(email_verified_at, now()) where id = $1`, userID); err != nil {
			return err
		}
		return audit(ctx, tx, userID, "", "auth.verify_email", userID, "")
	})
}

func (s *Service) ResendVerification(ctx context.Context, p *Principal) error {
	if p.EmailVerified {
		return nil
	}
	var token string
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		// Invalidate earlier verification links so only the newest works.
		if _, err := tx.Exec(ctx, `update auth_tokens set used_at = now() where user_id = $1 and purpose = 'verify_email' and used_at is null`, p.UserID); err != nil {
			return err
		}
		var err error
		token, err = issueToken(ctx, tx, p.UserID, "verify_email", verifyTokenTTL)
		return err
	})
	if err != nil {
		return err
	}
	s.send(ctx, verifyEmailMessage(p.Email, p.Locale, s.link(p.Locale, "verify-email", token)))
	return nil
}

// RequestPasswordReset always succeeds from the caller's point of view, so it
// cannot be used to discover which emails have accounts.
func (s *Service) RequestPasswordReset(ctx context.Context, rawEmail, ip string) error {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return nil
	}
	var userID, locale string
	err = s.Pool.QueryRow(ctx, `select id, locale from users where email = $1 and disabled_at is null`, email).Scan(&userID, &locale)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var token string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update auth_tokens set used_at = now() where user_id = $1 and purpose = 'reset_password' and used_at is null`, userID); err != nil {
			return err
		}
		var err error
		if token, err = issueToken(ctx, tx, userID, "reset_password", resetTokenTTL); err != nil {
			return err
		}
		return audit(ctx, tx, userID, "", "auth.reset_requested", userID, ip)
	})
	if err != nil {
		return err
	}
	s.send(ctx, resetPasswordMessage(email, locale, s.link(locale, "reset-password", token)))
	return nil
}

// ResetPassword sets a new password, signs out every existing session and
// returns a fresh session. Reaching the reset link also proves the email.
func (s *Service) ResetPassword(ctx context.Context, token, password, ua, ip string) (string, error) {
	if err := CheckPasswordPolicy(password); err != nil {
		return "", err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return "", err
	}
	var session string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		userID, err := consumeToken(ctx, tx, token, "reset_password")
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into password_credentials (user_id, hash) values ($1, $2)
			on conflict (user_id) do update set hash = excluded.hash, updated_at = now()`, userID, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update sessions set revoked_at = now() where user_id = $1 and revoked_at is null`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update users set email_verified_at = coalesce(email_verified_at, now()) where id = $1`, userID); err != nil {
			return err
		}
		var workspaceID string
		_ = tx.QueryRow(ctx, `select workspace_id from memberships where user_id = $1 order by (role = 'owner') desc, created_at limit 1`, userID).Scan(&workspaceID)
		if session, err = createSession(ctx, tx, userID, workspaceID, ua, ip); err != nil {
			return err
		}
		return audit(ctx, tx, userID, "", "auth.password_reset", userID, ip)
	})
	return session, err
}

// ChangePassword requires the current password and signs out other sessions.
func (s *Service) ChangePassword(ctx context.Context, p *Principal, current, next, ip string) error {
	if err := CheckPasswordPolicy(next); err != nil {
		return err
	}
	var hash string
	if err := s.Pool.QueryRow(ctx, `select hash from password_credentials where user_id = $1`, p.UserID).Scan(&hash); err != nil {
		BurnPasswordCheck(current)
		return ErrInvalidCredentials
	}
	if ok, _, err := VerifyPassword(current, hash); err != nil || !ok {
		return ErrInvalidCredentials
	}
	newHash, err := HashPassword(next)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update password_credentials set hash = $2, updated_at = now() where user_id = $1`, p.UserID, newHash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update sessions set revoked_at = now() where user_id = $1 and id <> $2 and revoked_at is null`, p.UserID, p.SessionID); err != nil {
			return err
		}
		return audit(ctx, tx, p.UserID, "", "auth.password_changed", p.UserID, ip)
	})
}

func (s *Service) ListSessions(ctx context.Context, p *Principal) ([]SessionInfo, error) {
	rows, err := s.Pool.Query(ctx, `select id, created_at, last_seen_at, coalesce(user_agent, '') from sessions
		where user_id = $1 and revoked_at is null and expires_at > now() and idle_expires_at > now()
		order by last_seen_at desc`, p.UserID)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (SessionInfo, error) {
		var si SessionInfo
		err := r.Scan(&si.ID, &si.CreatedAt, &si.LastSeenAt, &si.UserAgent)
		return si, err
	})
	for i := range list {
		list[i].Current = list[i].ID == p.SessionID
	}
	return list, err
}

// RevokeSession signs out one of the caller's own sessions. Another user's
// session id simply matches nothing.
func (s *Service) RevokeSession(ctx context.Context, p *Principal, sessionID string) (bool, error) {
	tag, err := s.Pool.Exec(ctx, `update sessions set revoked_at = now() where id = $1 and user_id = $2 and revoked_at is null`, sessionID, p.UserID)
	return tag.RowsAffected() == 1, err
}

func (s *Service) RevokeOtherSessions(ctx context.Context, p *Principal) error {
	_, err := s.Pool.Exec(ctx, `update sessions set revoked_at = now() where user_id = $1 and id <> $2 and revoked_at is null`, p.UserID, p.SessionID)
	return err
}

// SetActiveWorkspace switches the session's workspace after checking membership.
func (s *Service) SetActiveWorkspace(ctx context.Context, p *Principal, workspaceID string) error {
	tag, err := s.Pool.Exec(ctx, `update sessions set workspace_id = $3 where id = $1 and exists
		(select 1 from memberships where workspace_id = $3 and user_id = $2)`, p.SessionID, p.UserID, workspaceID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoSession
	}
	p.WorkspaceID = workspaceID
	return nil
}

// --- helpers ---

func createSession(ctx context.Context, tx pgx.Tx, userID, workspaceID, ua, ip string) (string, error) {
	token, hash, err := NewToken()
	if err != nil {
		return "", err
	}
	if len(ua) > 300 {
		ua = ua[:300]
	}
	var ws any
	if workspaceID != "" {
		ws = workspaceID
	}
	_, err = tx.Exec(ctx, `insert into sessions (token_hash, user_id, workspace_id, idle_expires_at, expires_at, user_agent, ip)
		values ($1, $2, $3, now() + $4::interval, now() + $5::interval, $6, $7)`,
		hash, userID, ws, pgInterval(IdleTimeout), pgInterval(AbsoluteTimeout), ua, ip)
	return token, err
}

func issueToken(ctx context.Context, tx pgx.Tx, userID, purpose string, ttl time.Duration) (string, error) {
	token, hash, err := NewToken()
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `insert into auth_tokens (user_id, purpose, token_hash, expires_at) values ($1, $2, $3, now() + $4::interval)`,
		userID, purpose, hash, pgInterval(ttl))
	return token, err
}

// consumeToken marks a token used and returns its user. A token works once.
func consumeToken(ctx context.Context, tx pgx.Tx, token, purpose string) (string, error) {
	var userID string
	err := tx.QueryRow(ctx, `update auth_tokens set used_at = now()
		where token_hash = $1 and purpose = $2 and used_at is null and expires_at > now()
		returning user_id`, HashToken(token), purpose).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidToken
	}
	return userID, err
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Audit records an action without content: no idea text, notes or secrets.
func Audit(ctx context.Context, db execer, actorID, workspaceID, action, target, ip string) error {
	return audit(ctx, db, actorID, workspaceID, action, target, ip)
}

func audit(ctx context.Context, db execer, actorID, workspaceID, action, target, ip string) error {
	var ws any
	if workspaceID != "" {
		ws = workspaceID
	}
	_, err := db.Exec(ctx, `insert into audit_events (actor_id, workspace_id, action, target_id, ip) values ($1, $2, $3, $4, $5)`,
		actorID, ws, action, target, nullIfEmpty(ip))
	return err
}

func pgInterval(d time.Duration) string { return fmt.Sprintf("%d seconds", int64(d.Seconds())) }

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Service) link(locale, path, token string) string {
	return fmt.Sprintf("%s/%s/%s?token=%s", strings.TrimRight(s.AppURL, "/"), locale, path, token)
}

func (s *Service) send(ctx context.Context, m Message) {
	if err := s.Mailer.Send(ctx, m); err != nil {
		slog.Error("send email", "template", m.Template, "err", err)
	}
}
