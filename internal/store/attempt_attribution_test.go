package store

import (
	"database/sql"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/domain"
)

func TestAppendAttemptPreservesAttributionAcrossSave(t *testing.T) {
	s, err := Open(testDB(t))
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer s.Close()

	now := time.Now().UTC()
	task := &domain.Task{
		ID:          "T1",
		Status:      domain.PLANNED,
		MaxAttempts: 3,
		CreatedAt:   now,
		UpdatedAt:   now,
		Attempts: []domain.Attempt{{
			Number: 1, Status: domain.PLANNED, Reason: "queued", Timestamp: now,
		}},
	}
	if err := s.Save(task); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	started := now.Add(time.Second)
	finished := started.Add(2 * time.Second)
	if err := s.AppendAttempt("T1", domain.Attempt{
		Number: 2, Status: domain.PLANNED, Reason: "analysis-only completed",
		Timestamp: finished, Duration: 2 * time.Second,
		WorkflowID: "plan-1", WorkUnitID: "T1", Capability: "PLAN", Role: "worker",
		Provider: "ollama", Model: "m", Outcome: "completed",
		Evidence: []string{"assignment:a1"}, StartedAt: started, FinishedAt: finished,
	}); err != nil {
		t.Fatalf("AppendAttempt failed: %v", err)
	}

	// A lifecycle save with a stale in-memory attempt list must not erase the
	// attributed analysis attempt.
	task.Attempts = []domain.Attempt{{Number: 1, Status: domain.PLANNED, Reason: "queued", Timestamp: now}}
	task.UpdatedAt = now.Add(3 * time.Second)
	if err := s.Save(task); err != nil {
		t.Fatalf("second Save failed: %v", err)
	}

	got, err := s.Get("T1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Status != domain.PLANNED {
		t.Errorf("status = %s, want PLANNED (analysis must not complete the task)", got.Status)
	}
	if len(got.Attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(got.Attempts))
	}
	var analytic domain.Attempt
	for _, a := range got.Attempts {
		if a.Number == 2 {
			analytic = a
		}
	}
	if analytic.WorkUnitID != "T1" || analytic.Outcome != "completed" || analytic.WorkflowID != "plan-1" {
		t.Errorf("attribution lost: %+v", analytic)
	}
	if len(analytic.Evidence) != 1 || analytic.Evidence[0] != "assignment:a1" {
		t.Errorf("evidence = %v, want assignment:a1", analytic.Evidence)
	}
}

func TestAppendAttemptUpsertsSameNumber(t *testing.T) {
	s, err := Open(testDB(t))
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer s.Close()

	now := time.Now().UTC()
	task := &domain.Task{ID: "T1", Status: domain.PLANNED, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if err := s.Save(task); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	for _, outcome := range []string{"failed", "completed"} {
		if err := s.AppendAttempt("T1", domain.Attempt{
			Number: 1, Status: domain.PLANNED, WorkUnitID: "T1", Outcome: outcome, Timestamp: now,
		}); err != nil {
			t.Fatalf("AppendAttempt(%s): %v", outcome, err)
		}
	}
	got, err := s.Get("T1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(got.Attempts) != 1 || got.Attempts[0].Outcome != "completed" {
		t.Fatalf("attempts = %+v, want one completed row", got.Attempts)
	}
}

func TestMigrationSevenToEightAddsAttributionColumns(t *testing.T) {
	path := testDB(t)
	db, err := sql.Open(driverName, "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open raw db: %v", err)
	}
	s := &Store{db: db}
	for _, migrate := range []func() error{s.createSchema, s.migrateHandoffs, s.migrateExecutionMode, s.migrateDiscoveryIterations, s.migrateRequiredEvidence, s.migrateBlockedDetail, s.migrateNotifications} {
		if err := migrate(); err != nil {
			t.Fatalf("v7 migration failed: %v", err)
		}
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 7 {
		t.Fatalf("pre-upgrade version = %d, err=%v, want 7", version, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close raw db: %v", err)
	}

	upgraded, err := Open(path)
	if err != nil {
		t.Fatalf("Open upgraded failed: %v", err)
	}
	defer upgraded.Close()
	if err := upgraded.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 8 {
		t.Fatalf("post-upgrade version = %d, err=%v, want 8", version, err)
	}
	cols, err := tableColumnsFromDB(upgraded.db)
	if err != nil {
		t.Fatalf("read columns: %v", err)
	}
	for _, col := range []string{"workflow_id", "work_unit_id", "capability", "role", "provider", "model", "locality", "worktree", "outcome", "failure_code", "evidence", "started_at", "finished_at"} {
		if !cols[col] {
			t.Errorf("column %s missing after migration", col)
		}
	}
	// A second run is a safe no-op.
	if err := upgraded.migrateAttemptAttribution(); err != nil {
		t.Fatalf("idempotent migration failed: %v", err)
	}
}

func tableColumnsFromDB(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query("PRAGMA table_info(task_attempts)")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}
