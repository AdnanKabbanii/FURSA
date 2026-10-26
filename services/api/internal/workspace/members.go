package workspace

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/fursa/fursa/services/api/internal/auth"
)

const inviteTTL = 7 * 24 * time.Hour

type Member struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type Invite struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) Members(ctx context.Context, a *Access) ([]Member, []Invite, error) {
	rows, err := s.Pool.Query(ctx, `select u.id, u.email, m.role, m.created_at from memberships m join users u on u.id = m.user_id
		where m.workspace_id = $1 order by (m.role = 'owner') desc, m.created_at`, a.WorkspaceID)
	if err != nil {
		return nil, nil, err
	}
	members, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Member, error) {
		var m Member
		err := r.Scan(&m.UserID, &m.Email, &m.Role, &m.JoinedAt)
		return m, err
	})
	if err != nil {
		return nil, nil, err
	}
	invites := []Invite{}
	// Only the owner sees pending invitee emails.
	if a.IsOwner() {
		rows, err = s.Pool.Query(ctx, `select id, email, expires_at, created_at from invites
			where workspace_id = $1 and accepted_at is null and revoked_at is null and expires_at > now() order by created_at`, a.WorkspaceID)
		if err != nil {
			return nil, nil, err
		}
		invites, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Invite, error) {
			var i Invite
			err := r.Scan(&i.ID, &i.Email, &i.ExpiresAt, &i.CreatedAt)
			return i, err
		})
	}
	return members, invites, err
}

// seatsInUse counts members plus pending invites, so outstanding invitations
// cannot oversubscribe the plan's seats.
func seatsInUse(ctx context.Context, tx pgx.Tx, workspaceID string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `select (select count(*) from memberships where workspace_id = $1)
		+ (select count(*) from invites where workspace_id = $1 and accepted_at is null and revoked_at is null and expires_at > now())`, workspaceID).Scan(&n)
	return n, err
}

func (s *Service) CreateInvite(ctx context.Context, a *Access, rawEmail string) (Invite, error) {
	if !a.IsOwner() {
		return Invite{}, ErrForbidden
	}
	email, err := auth.NormalizeEmail(rawEmail)
	if err != nil {
		return Invite{}, invalid("email")
	}
	var inv Invite
	var token, workspaceName string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		var already bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from memberships m join users u on u.id = m.user_id
			where m.workspace_id = $1 and u.email = $2)`, a.WorkspaceID, email).Scan(&already); err != nil {
			return err
		}
		if already {
			return &Error{Status: http.StatusConflict, Code: "ALREADY_MEMBER"}
		}
		// Re-inviting replaces the earlier pending invite.
		if _, err := tx.Exec(ctx, `update invites set revoked_at = now() where workspace_id = $1 and email = $2 and accepted_at is null and revoked_at is null`,
			a.WorkspaceID, email); err != nil {
			return err
		}
		used, err := seatsInUse(ctx, tx, a.WorkspaceID)
		if err != nil {
			return err
		}
		if used >= a.Plan.Seats {
			return limitReached("SEAT_LIMIT", a.Plan.Seats, a.Plan.Code)
		}
		var hash []byte
		if token, hash, err = auth.NewToken(); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select name from workspaces where id = $1`, a.WorkspaceID).Scan(&workspaceName); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `insert into invites (workspace_id, email, token_hash, invited_by, expires_at)
			values ($1, $2, $3, $4, now() + make_interval(secs => $5)) returning id, email, expires_at, created_at`,
			a.WorkspaceID, email, hash, a.UserID, inviteTTL.Seconds()).Scan(&inv.ID, &inv.Email, &inv.ExpiresAt, &inv.CreatedAt); err != nil {
			return err
		}
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "member.invite", inv.ID, "")
	})
	if err != nil {
		return Invite{}, err
	}
	link := fmt.Sprintf("%s/ar/invite?token=%s", strings.TrimRight(s.AppURL, "/"), token)
	if err := s.Mailer.Send(ctx, auth.InviteMessage(email, workspaceName, link)); err != nil {
		slog.Error("send invite", "err", err)
	}
	return inv, nil
}

func (s *Service) RevokeInvite(ctx context.Context, a *Access, id string) error {
	if !a.IsOwner() {
		return ErrForbidden
	}
	tag, err := s.Pool.Exec(ctx, `update invites set revoked_at = now() where id = $1 and workspace_id = $2 and accepted_at is null and revoked_at is null`, id, a.WorkspaceID)
	if err != nil {
		return notFound(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AcceptInvite joins the inviting workspace. The signed-in user's verified
// email must match the invitation, so a forwarded link cannot be used by
// someone else, and an unverified account cannot claim another's address.
func (s *Service) AcceptInvite(ctx context.Context, p *auth.Principal, token string) (string, error) {
	if !p.EmailVerified {
		return "", &Error{Status: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED"}
	}
	var workspaceID string
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var inviteID, email string
		err := tx.QueryRow(ctx, `select id, workspace_id, email from invites
			where token_hash = $1 and accepted_at is null and revoked_at is null and expires_at > now() for update`,
			auth.HashToken(token)).Scan(&inviteID, &workspaceID, &email)
		if errors.Is(err, pgx.ErrNoRows) {
			return &Error{Status: http.StatusNotFound, Code: "INVITE_INVALID"}
		}
		if err != nil {
			return err
		}
		if email != p.Email {
			return &Error{Status: http.StatusForbidden, Code: "INVITE_EMAIL_MISMATCH"}
		}
		if err := lockWorkspace(ctx, tx, workspaceID); err != nil {
			return err
		}
		var seats, members int
		if err := tx.QueryRow(ctx, `select p.seats, (select count(*) from memberships where workspace_id = w.id)
			from workspaces w join plans p on p.code = w.plan_code where w.id = $1`, workspaceID).Scan(&seats, &members); err != nil {
			return err
		}
		// The plan may have been downgraded since the invite was sent.
		if members >= seats {
			return &Error{Status: http.StatusForbidden, Code: "SEAT_LIMIT", Details: map[string]any{"limit": seats}}
		}
		if _, err := tx.Exec(ctx, `insert into memberships (workspace_id, user_id, role) values ($1, $2, 'member') on conflict do nothing`, workspaceID, p.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update invites set accepted_at = now() where id = $1`, inviteID); err != nil {
			return err
		}
		return auth.Audit(ctx, tx, p.UserID, workspaceID, "member.join", inviteID, "")
	})
	return workspaceID, err
}

// RemoveMember lets the owner remove a member, or a member leave. The owner
// cannot be removed. Removal takes effect on the member's next request,
// because every request re-checks membership.
func (s *Service) RemoveMember(ctx context.Context, a *Access, userID string) error {
	if !a.IsOwner() && userID != a.UserID {
		return ErrForbidden
	}
	tag, err := s.Pool.Exec(ctx, `delete from memberships where workspace_id = $1 and user_id = $2 and role <> 'owner'`, a.WorkspaceID, userID)
	if err != nil {
		return notFound(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return auth.Audit(ctx, s.Pool, a.UserID, a.WorkspaceID, "member.remove", userID, "")
}
