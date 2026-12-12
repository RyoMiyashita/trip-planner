package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

// recorder is a stand-in database. It has no SQL engine: it records the
// statements it is given and whether the transaction was committed or rolled
// back, which is what CreatePlanWithActivities is responsible for.
type recorder struct {
	mu sync.Mutex

	execs      []string
	begun      int
	committed  int
	rolledBack int

	// failExecAt makes the Nth Exec (1 based) fail. 0 disables it.
	failExecAt int
	failBegin  bool
	failCommit bool
}

var errInjected = errors.New("injected failure")

func (r *recorder) Connect(context.Context) (driver.Conn, error) { return &recorderConn{r: r}, nil }
func (r *recorder) Driver() driver.Driver                        { return recorderDriver{} }

type recorderDriver struct{}

func (recorderDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("recorder: open by name is not supported")
}

type recorderConn struct{ r *recorder }

func (c *recorderConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("recorder: prepare is not supported")
}
func (c *recorderConn) Close() error { return nil }
func (c *recorderConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *recorderConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.r.failBegin {
		return nil, errInjected
	}
	c.r.begun++
	return recorderTx{r: c.r}, nil
}

func (c *recorderConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	c.r.execs = append(c.r.execs, query)
	if c.r.failExecAt == len(c.r.execs) {
		return nil, errInjected
	}
	// IDs start at 100 so they cannot be confused with slice positions.
	return recorderResult(100 + len(c.r.execs)), nil
}

type recorderTx struct{ r *recorder }

func (t recorderTx) Commit() error {
	t.r.mu.Lock()
	defer t.r.mu.Unlock()
	if t.r.failCommit {
		return errInjected
	}
	t.r.committed++
	return nil
}

func (t recorderTx) Rollback() error {
	t.r.mu.Lock()
	defer t.r.mu.Unlock()
	t.r.rolledBack++
	return nil
}

type recorderResult int64

func (r recorderResult) LastInsertId() (int64, error) { return int64(r), nil }
func (r recorderResult) RowsAffected() (int64, error) { return 1, nil }

func newDraftFixture() (*domain.Plan, []*domain.PlanActivity) {
	date := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	plan := &domain.Plan{Title: "長野の旅", Visibility: domain.VisibilityPrivate, OwnerID: 7}
	activities := []*domain.PlanActivity{
		{Date: date, Title: "新幹線", Category: domain.PlanActivityCategoryTransport, CreatedBy: 7},
		{Date: date, Title: "そば", Category: domain.PlanActivityCategoryMeal, SortOrder: 1, CreatedBy: 7},
	}
	return plan, activities
}

func TestCreatePlanWithActivities(t *testing.T) {
	t.Run("inserts the plan then its activities and commits", func(t *testing.T) {
		rec := &recorder{}
		repo := NewPlanDraftRepository(sql.OpenDB(rec))
		plan, activities := newDraftFixture()

		if err := repo.CreatePlanWithActivities(context.Background(), plan, activities); err != nil {
			t.Fatalf("CreatePlanWithActivities: %v", err)
		}

		if rec.begun != 1 || rec.committed != 1 || rec.rolledBack != 0 {
			t.Errorf("begun = %d, committed = %d, rolled back = %d", rec.begun, rec.committed, rec.rolledBack)
		}
		if len(rec.execs) != 3 {
			t.Fatalf("statements = %d, want 3", len(rec.execs))
		}
		if !strings.Contains(rec.execs[0], "INSERT INTO plans") {
			t.Errorf("first statement = %q", rec.execs[0])
		}
		for _, q := range rec.execs[1:] {
			if !strings.Contains(q, "INSERT INTO plan_activities") {
				t.Errorf("activity statement = %q", q)
			}
		}
		if plan.ID != 101 {
			t.Errorf("plan id = %d, want 101", plan.ID)
		}
		for i, a := range activities {
			if a.PlanID != 101 || a.ID != uint64(102+i) {
				t.Errorf("activity %d: plan id = %d, id = %d", i, a.PlanID, a.ID)
			}
		}
	})

	t.Run("commits a plan without activities", func(t *testing.T) {
		rec := &recorder{}
		repo := NewPlanDraftRepository(sql.OpenDB(rec))
		plan, _ := newDraftFixture()

		if err := repo.CreatePlanWithActivities(context.Background(), plan, nil); err != nil {
			t.Fatalf("CreatePlanWithActivities: %v", err)
		}
		if len(rec.execs) != 1 || rec.committed != 1 {
			t.Errorf("statements = %d, committed = %d", len(rec.execs), rec.committed)
		}
	})

	failures := map[string]*recorder{
		"the plan insert":          {failExecAt: 1},
		"the first activity":       {failExecAt: 2},
		"the last activity insert": {failExecAt: 3},
	}
	for name, rec := range failures {
		t.Run("rolls back when "+name+" fails", func(t *testing.T) {
			repo := NewPlanDraftRepository(sql.OpenDB(rec))
			plan, activities := newDraftFixture()

			err := repo.CreatePlanWithActivities(context.Background(), plan, activities)
			if !errors.Is(err, errInjected) {
				t.Fatalf("err = %v, want the injected failure", err)
			}
			if rec.committed != 0 || rec.rolledBack != 1 {
				t.Errorf("committed = %d, rolled back = %d", rec.committed, rec.rolledBack)
			}
			if len(rec.execs) != rec.failExecAt {
				t.Errorf("statements = %d, want it to stop at %d", len(rec.execs), rec.failExecAt)
			}
			if plan.ID != 0 || activities[0].ID != 0 || activities[0].PlanID != 0 {
				t.Errorf("IDs were set after a rollback: plan %d, activity %+v", plan.ID, activities[0])
			}
		})
	}

	t.Run("reports a failed commit and sets no IDs", func(t *testing.T) {
		rec := &recorder{failCommit: true}
		repo := NewPlanDraftRepository(sql.OpenDB(rec))
		plan, activities := newDraftFixture()

		err := repo.CreatePlanWithActivities(context.Background(), plan, activities)
		if !errors.Is(err, errInjected) {
			t.Fatalf("err = %v, want the injected failure", err)
		}
		if plan.ID != 0 || activities[0].ID != 0 {
			t.Errorf("IDs were set after a failed commit: plan %d, activity %d", plan.ID, activities[0].ID)
		}
	})

	t.Run("reports a failed begin", func(t *testing.T) {
		rec := &recorder{failBegin: true}
		repo := NewPlanDraftRepository(sql.OpenDB(rec))
		plan, activities := newDraftFixture()

		err := repo.CreatePlanWithActivities(context.Background(), plan, activities)
		if !errors.Is(err, errInjected) {
			t.Fatalf("err = %v, want the injected failure", err)
		}
		if len(rec.execs) != 0 {
			t.Errorf("statements = %d, want none", len(rec.execs))
		}
	})
}
