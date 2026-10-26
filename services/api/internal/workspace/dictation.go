package workspace

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// DictationSessionMax is the longest one token's session may run; the
	// browser stops recording at this point and asks for a new session.
	DictationSessionMax = 300
	// dictationMinSeconds is the smallest useful reservation. Below it the
	// workspace is treated as out of minutes.
	dictationMinSeconds = 15
	// dictationGraceSeconds covers the gap between the browser's stop and
	// its finish call before an open session is charged in full.
	dictationGraceSeconds = 60
)

type DictationSession struct {
	ID         string    `json:"id"`
	Language   string    `json:"language"`
	MaxSeconds int       `json:"max_seconds"`
	ResetAt    time.Time `json:"-"`
}

// StartDictation reserves up to DictationSessionMax seconds of the
// workspace's monthly dictation allowance. The caller issues the provider
// token only after this succeeds, and calls CancelDictation if that fails.
func (s *Service) StartDictation(ctx context.Context, a *Access, language string) (DictationSession, error) {
	d := DictationSession{Language: language}
	if language != "en" && language != "ar" {
		return d, invalid("language")
	}
	if a.Plan.DictationSecondsPerPeriod == 0 {
		return d, &Error{Status: http.StatusForbidden, Code: "PLAN_EXCLUDES_DICTATION"}
	}
	if !a.EmailVerified {
		return d, &Error{Status: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED"}
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		if err := expireDictation(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		periodID, got, end, err := reserveUnits(ctx, tx, a, "dictation_seconds", a.Plan.DictationSecondsPerPeriod, DictationSessionMax, dictationMinSeconds)
		if err != nil {
			return err
		}
		d.MaxSeconds, d.ResetAt = got, end
		return tx.QueryRow(ctx, `insert into dictation_sessions (workspace_id, user_id, quota_period_id, language, reserved_seconds)
			values ($1, $2, $3, $4, $5) returning id`, a.WorkspaceID, a.UserID, periodID, language, got).Scan(&d.ID)
	})
	return d, err
}

// FinishDictation settles a session the caller started. It charges the
// wall-clock time since the token was issued, capped at the reservation, and
// returns the rest to the allowance. The browser reports nothing, so a
// client cannot under-report its own use. Finishing twice is a no-op.
func (s *Service) FinishDictation(ctx context.Context, a *Access, id string) (int, error) {
	return s.settleDictation(ctx, a, id, false)
}

// CancelDictation releases a session whose provider token was never issued.
func (s *Service) CancelDictation(ctx context.Context, a *Access, id string) error {
	_, err := s.settleDictation(ctx, a, id, true)
	return err
}

func (s *Service) settleDictation(ctx context.Context, a *Access, id string, free bool) (int, error) {
	var charged int
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var periodID string
		var reserved int
		var created time.Time
		var done *int
		err := tx.QueryRow(ctx, `select quota_period_id, reserved_seconds, created_at, charged_seconds from dictation_sessions
			where id = $1 and workspace_id = $2 and user_id = $3 for update`, id, a.WorkspaceID, a.UserID).Scan(&periodID, &reserved, &created, &done)
		if err != nil {
			return notFound(err)
		}
		if done != nil {
			charged = *done
			return nil
		}
		if !free {
			charged = min(reserved, int(math.Ceil(time.Since(created).Seconds())))
		}
		if _, err := tx.Exec(ctx, `update dictation_sessions set charged_seconds = $2, settled_at = now() where id = $1`, id, charged); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count - $2, committed_count = committed_count + $3 where id = $1`,
			periodID, reserved, charged)
		return err
	})
	return charged, err
}

// expireDictation charges in full any session left open past its reservation
// (tab closed, network lost), so held seconds do not block the allowance.
func expireDictation(ctx context.Context, tx pgx.Tx, workspaceID string) error {
	_, err := tx.Exec(ctx, `with expired as (
			update dictation_sessions set charged_seconds = reserved_seconds, settled_at = now()
			where workspace_id = $1 and settled_at is null and created_at + make_interval(secs => reserved_seconds + $2) < now()
			returning quota_period_id, reserved_seconds
		), totals as (select quota_period_id, sum(reserved_seconds)::int as n from expired group by quota_period_id)
		update quota_periods q set reserved_count = q.reserved_count - t.n, committed_count = q.committed_count + t.n
		from totals t where q.id = t.quota_period_id`, workspaceID, dictationGraceSeconds)
	return err
}
