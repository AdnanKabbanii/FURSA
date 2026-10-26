package workspace

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/fursa/fursa/services/api/internal/auth"
)

type Project struct {
	ID           string     `json:"id"`
	Idea         string     `json:"idea"`
	BuyerSegment string     `json:"buyer_segment"`
	CountryCode  string     `json:"country_code"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ArchivedAt   *time.Time `json:"archived_at"`
	Version      int        `json:"version"`
}

type ProjectInput struct {
	Idea         string `json:"idea"`
	BuyerSegment string `json:"buyer_segment"`
	CountryCode  string `json:"country_code"`
	Version      int    `json:"version"`
}

// Countries a project may target. Coverage is shown separately; choosing a
// country does not imply research exists for it.
var allowedCountries = map[string]bool{"LB": true, "SA": true, "AE": true}

func (in *ProjectInput) validate() error {
	in.Idea, in.BuyerSegment = strings.TrimSpace(in.Idea), strings.TrimSpace(in.BuyerSegment)
	in.CountryCode = strings.ToUpper(strings.TrimSpace(in.CountryCode))
	if n := utf8.RuneCountInString(in.Idea); n < 50 || n > 2000 {
		return invalid("idea")
	}
	if n := utf8.RuneCountInString(in.BuyerSegment); n < 2 || n > 300 {
		return invalid("buyer_segment")
	}
	if !allowedCountries[in.CountryCode] {
		return invalid("country_code")
	}
	return nil
}

const projectCols = `id, idea, buyer_segment, country_code, status, created_at, updated_at, archived_at, version`

func scanProject(r pgx.Row) (Project, error) {
	var p Project
	err := r.Scan(&p.ID, &p.Idea, &p.BuyerSegment, &p.CountryCode, &p.Status, &p.CreatedAt, &p.UpdatedAt, &p.ArchivedAt, &p.Version)
	return p, err
}

func (s *Service) ListProjects(ctx context.Context, a *Access) ([]Project, error) {
	rows, err := s.Pool.Query(ctx, `select `+projectCols+` from projects where workspace_id = $1
		order by status, updated_at desc`, a.WorkspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Project, error) { return scanProject(r) })
}

func (s *Service) GetProject(ctx context.Context, a *Access, id string) (Project, error) {
	p, err := scanProject(s.Pool.QueryRow(ctx, `select `+projectCols+` from projects where id = $1 and workspace_id = $2`, id, a.WorkspaceID))
	return p, notFound(err)
}

// CreateProject enforces the plan's active-project cap under a workspace lock
// so concurrent requests cannot exceed it.
func (s *Service) CreateProject(ctx context.Context, a *Access, in ProjectInput) (Project, error) {
	if err := in.validate(); err != nil {
		return Project{}, err
	}
	var p Project
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := s.checkProjectCap(ctx, tx, a); err != nil {
			return err
		}
		var err error
		p, err = scanProject(tx.QueryRow(ctx, `insert into projects (workspace_id, idea, buyer_segment, country_code, created_by)
			values ($1, $2, $3, $4, $5) returning `+projectCols, a.WorkspaceID, in.Idea, in.BuyerSegment, in.CountryCode, a.UserID))
		if err != nil {
			return err
		}
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "project.create", p.ID, "")
	})
	return p, err
}

func (s *Service) checkProjectCap(ctx context.Context, tx pgx.Tx, a *Access) error {
	if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
		return err
	}
	var active int
	if err := tx.QueryRow(ctx, `select count(*) from projects where workspace_id = $1 and status = 'active'`, a.WorkspaceID).Scan(&active); err != nil {
		return err
	}
	if active >= a.Plan.ActiveProjects {
		return limitReached("ACTIVE_PROJECT_LIMIT", a.Plan.ActiveProjects, a.Plan.Code)
	}
	return nil
}

// UpdateProject uses optimistic concurrency: the caller sends the version it
// edited, and a stale version returns 409 instead of overwriting.
func (s *Service) UpdateProject(ctx context.Context, a *Access, id string, in ProjectInput) (Project, error) {
	if err := in.validate(); err != nil {
		return Project{}, err
	}
	p, err := scanProject(s.Pool.QueryRow(ctx, `update projects set idea = $3, buyer_segment = $4, country_code = $5,
		version = version + 1, updated_at = now()
		where id = $1 and workspace_id = $2 and version = $6 and status = 'active' returning `+projectCols,
		id, a.WorkspaceID, in.Idea, in.BuyerSegment, in.CountryCode, in.Version))
	if errors.Is(err, pgx.ErrNoRows) {
		if _, gerr := s.GetProject(ctx, a, id); gerr != nil {
			return Project{}, gerr
		}
		return Project{}, ErrConflict
	}
	return p, err
}

func (s *Service) ArchiveProject(ctx context.Context, a *Access, id string) (Project, error) {
	p, err := scanProject(s.Pool.QueryRow(ctx, `update projects set status = 'archived', archived_at = now(), updated_at = now()
		where id = $1 and workspace_id = $2 returning `+projectCols, id, a.WorkspaceID))
	return p, notFound(err)
}

// ResumeProject re-checks the active-project cap, so a downgraded workspace
// keeps its archived work but can only reactivate within its plan.
func (s *Service) ResumeProject(ctx context.Context, a *Access, id string) (Project, error) {
	var p Project
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		cur, err := scanProject(tx.QueryRow(ctx, `select `+projectCols+` from projects where id = $1 and workspace_id = $2`, id, a.WorkspaceID))
		if err != nil {
			return notFound(err)
		}
		if cur.Status == "active" {
			p = cur
			return nil
		}
		if err := s.checkProjectCap(ctx, tx, a); err != nil {
			return err
		}
		p, err = scanProject(tx.QueryRow(ctx, `update projects set status = 'active', archived_at = null, updated_at = now()
			where id = $1 and workspace_id = $2 returning `+projectCols, id, a.WorkspaceID))
		return err
	})
	return p, err
}

// requireProject confirms the project belongs to the caller's workspace
// before a child row is read or written.
func (s *Service) requireProject(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, a *Access, projectID string, mustBeActive bool) error {
	var status string
	err := q.QueryRow(ctx, `select status from projects where id = $1 and workspace_id = $2`, projectID, a.WorkspaceID).Scan(&status)
	if err != nil {
		return notFound(err)
	}
	if mustBeActive && status != "active" {
		return &Error{Status: 409, Code: "PROJECT_ARCHIVED"}
	}
	return nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	// A malformed UUID from the client is also "not found", never a 500.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return ErrNotFound
	}
	return err
}
