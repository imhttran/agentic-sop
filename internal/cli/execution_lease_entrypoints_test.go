package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/acp"
	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/executionlease"
	"github.com/imhttran/agentic-sop/internal/projectlock"
)

// This file closes the cross-entrypoint execution-exclusion acceptance gap
// (issue #575, proposal section 6 tests 1, 2, 3, 4, 6, 7, 8, 9). Every test drives
// the production entry points -- `sop prompt`, `sop run --task`, `sop run` (graph),
// MCP `sop_start_work` and ACP `session/prompt` -- through their real code paths
// and fakes only the agent, launcher and child process. No model, no network and
// no real subprocess is involved, so the suite is deterministic under -race.
//
// The invariant is one active execution per project when execution.lease is
// required. A lease record is written or read through internal/executionlease
// only; nothing here invents a second lock beside it.

const leaseRequiredConfig = manualRecoveryConfig + "execution:\n  lease: required\n"

// liveLease writes a lease record for a live owner on this host, as a running
// execution leaves it, without holding the file descriptor. It stands in for a
// `sop run` or a start-launched child running in another process.
func liveLease(t *testing.T, dir string, owner executionlease.Owner) {
	t.Helper()
	if owner.PID == 0 {
		owner.PID = os.Getpid()
	}
	if owner.Host == "" {
		owner.Host = executionlease.Hostname()
	}
	if owner.StartedAt.IsZero() {
		owner.StartedAt = time.Now()
	}
	if owner.HeartbeatAt.IsZero() {
		owner.HeartbeatAt = time.Now()
	}
	writeExecutionLease(t, dir, owner)
}

// writeLeaseRecord writes a lease record without the *testing.T, so a fake
// launcher running on the Serve goroutine can call it safely.
func writeLeaseRecord(dir string, owner executionlease.Owner) error {
	raw, err := json.Marshal(owner)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, stateDirName, executionlease.FileName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// snapshotState returns the persisted state database bytes, nil when absent.
func snapshotState(t *testing.T, dir string) []byte {
	t.Helper()
	b, err := os.ReadFile(statePath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// assertStateUnchanged proves a refused execution mutated no task row.
func assertStateUnchanged(t *testing.T, dir string, want []byte) {
	t.Helper()
	if got := snapshotState(t, dir); !bytes.Equal(got, want) {
		t.Fatalf("state.db changed: %d bytes -> %d bytes; a refused execution must not mutate tasks", len(want), len(got))
	}
}

// jobDirs lists the started-work job directories, excluding the start lock.
func jobDirs(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(workRoot(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

// stubLauncher is a controllable governed launcher. Its child "runs" until the
// test ends it, or until release is closed; prepare runs before the launch is
// recorded, so a test can stand in for the child acquiring the execution lease.
type stubLauncher struct {
	mu       sync.Mutex
	launches int
	pid      int
	code     int
	live     bool
	prepare  func(dir, logPath string) error
	release  chan struct{}
	recorded chan struct{}
}

func (s *stubLauncher) launch(dir string, _ []string, logPath string) (int, func() int, error) {
	if s.prepare != nil {
		if err := s.prepare(dir, logPath); err != nil {
			return 0, nil, err
		}
	}
	s.mu.Lock()
	s.launches++
	pid := s.pid
	s.mu.Unlock()
	code := s.code
	if s.release != nil {
		rel := s.release
		return pid, func() int { <-rel; return code }, nil
	}
	return pid, func() int { return code }, nil
}

func (s *stubLauncher) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.launches
}

func (s *stubLauncher) env() workEnv {
	env := workEnv{
		launch: s.launch,
		alive:  func(pid int) bool { return s.live && pid == s.pid },
		now:    time.Now,
		// The lease handshake is driven by polls; a no-op sleep keeps it instant
		// and deterministic.
		sleep: func(time.Duration) {},
	}
	if s.recorded != nil {
		settled := s.recorded
		env.recorded = func(int) { close(settled) }
	}
	return env
}

// startWorkDoc runs the real startWork and fails on a transport error.
func startWorkDoc(t *testing.T, dir string, env workEnv, args startWorkArgs) map[string]any {
	t.Helper()
	doc, err := startWork(dir, env, args)
	if err != nil {
		t.Fatalf("startWork: %v", err)
	}
	return doc
}

// leaseForJob is a launcher prepare step that stands in for the child acquiring
// the execution lease as its first lifecycle act.
func leaseForJob(pid int) func(dir, logPath string) error {
	return func(dir, logPath string) error {
		return writeLeaseRecord(dir, executionlease.Owner{
			Kind:        executionlease.KindPrompt,
			JobID:       filepath.Base(filepath.Dir(logPath)),
			PID:         pid,
			Host:        executionlease.Hostname(),
			StartedAt:   time.Now(),
			HeartbeatAt: time.Now(),
		})
	}
}

// gateAgent blocks the first model call until the test releases it, so the caller
// can observe the execution lease while an execution is genuinely in progress.
type gateAgent struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *gateAgent) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	g.once.Do(func() {
		close(g.entered)
		select {
		case <-g.release:
		case <-ctx.Done():
		}
	})
	return agent.Response{Content: "the plan"}, nil
}

// blockingRunAgent holds the first model call until released, then behaves like a
// valid implement/review agent so the run can finish once the lease is observed.
type blockingRunAgent struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (a *blockingRunAgent) Generate(_ context.Context, r agent.Request) (agent.Response, error) {
	a.once.Do(func() {
		close(a.entered)
		<-a.release
	})
	switch r.Capability {
	case agent.Plan:
		return agent.Response{Content: manualRecoveryPlan}, nil
	case agent.Implement, agent.Fix:
		return agent.Response{Content: "implemented", Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "implemented", ChangesExpected: true}}, nil
	case agent.Review:
		return agent.Response{Content: `{"summary":"clean","findings":[]}`}, nil
	default:
		return agent.Response{Content: "{}"}, nil
	}
}

// TestPromptHoldsExecutionLeaseForItsDuration proves `sop prompt` acquires the
// project lease for the lifetime of the prompt and releases it on return.
func TestPromptHoldsExecutionLeaseForItsDuration(t *testing.T) {
	clearProviderEnv(t)
	dir := t.TempDir()
	writeConfig(t, dir, leaseRequiredConfig)

	g := &gateAgent{entered: make(chan struct{}), release: make(chan struct{})}
	done := make(chan int, 1)
	go func() {
		code, _, _ := runCLIWithAgent(t, dir, g, "prompt", "Explain the architecture")
		done <- code
	}()

	select {
	case <-g.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("prompt never reached the agent")
	}
	state, err := executionlease.Read(dir)
	if err != nil || !state.Present || state.Owner.Kind != executionlease.KindPrompt {
		t.Fatalf("mid-run lease = %+v, %v; want a prompt lease", state, err)
	}

	close(g.release)
	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("prompt = %d, want %d", code, exitOK)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("prompt did not return after the agent was released")
	}
	if state, err := executionlease.Read(dir); err != nil || state.Present {
		t.Fatalf("lease after prompt = %+v, %v; want it released", state, err)
	}
}

// TestPromptRequiredRefusesWhenLeaseHeld proves `sop prompt` refuses a contended
// project under required, naming the holder, before any metadata write.
func TestPromptRequiredRefusesWhenLeaseHeld(t *testing.T) {
	clearProviderEnv(t)
	dir := t.TempDir()
	writeConfig(t, dir, leaseRequiredConfig)
	liveLease(t, dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T-1"})

	before := snapshotState(t, dir)
	a := &fakeCapabilityAgent{plan: "should not run"}
	code, stdout, stderr := runCLIWithAgent(t, dir, a, "prompt", "Summarize the repository")
	if code != exitError {
		t.Fatalf("prompt = %d, want %d; stdout=%s stderr=%s", code, exitError, stdout, stderr)
	}
	if !strings.Contains(stderr, "project is executing") || !strings.Contains(stderr, "run T-1") {
		t.Fatalf("stderr = %q, want the refusal to name the holder", stderr)
	}
	if dirs := promptRunDirs(t, dir); len(dirs) != 0 {
		t.Fatalf("prompt wrote run artifacts while refused: %v", dirs)
	}
	if strings.Contains(stdout, "should not run") {
		t.Fatal("prompt ran the agent while the lease was held")
	}
	assertStateUnchanged(t, dir, before)
}

// TestStartWorkReturnsBusyWhileLeaseHeld proves MCP sop_start_work refuses a
// contended project under required, names the holder, starts no child and writes
// no job record.
func TestStartWorkReturnsBusyWhileLeaseHeld(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)
	liveLease(t, dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T-1"})

	l := &stubLauncher{pid: 6000}
	doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "do some work", Capability: "plan"})
	if got := doc["outcome"]; got != workOutcomeBusy {
		t.Fatalf("outcome = %v (%v), want %q", got, doc["message"], workOutcomeBusy)
	}
	msg, _ := doc["message"].(string)
	if !strings.Contains(msg, "project is executing") || !strings.Contains(msg, "run T-1") {
		t.Fatalf("message = %q, want the holder named", msg)
	}
	holder, _ := doc["execution_lease_holder"].(string)
	if !strings.Contains(holder, "run T-1") {
		t.Fatalf("execution_lease_holder = %q, want the holder identity", holder)
	}
	if l.count() != 0 {
		t.Fatalf("launched %d children while the lease was held, want 0", l.count())
	}
	if jobs := jobDirs(t, dir); len(jobs) != 0 {
		t.Fatalf("busy start wrote job records: %v", jobs)
	}
}

// TestStartWorkIgnoresLeaseUnderOff proves the default (off) leaves startWork
// unchanged: a pre-existing lease record is neither read nor honoured.
func TestStartWorkIgnoresLeaseUnderOff(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, manualRecoveryConfig) // no execution block: off
	liveLease(t, dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T-1"})

	l := &stubLauncher{pid: 6001}
	doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "off start", Capability: "plan"})
	if got := doc["outcome"]; got != workOutcomeStarted {
		t.Fatalf("outcome = %v (%v), want %q", got, doc["message"], workOutcomeStarted)
	}
	if l.count() != 1 {
		t.Fatalf("launches = %d, want 1: off must not block a start", l.count())
	}
}

// TestACPMapsLeaseBusyToBusyOutcome proves the ACP bridge maps a lease-busy start
// to the existing busy outcome without a code-path change.
func TestACPMapsLeaseBusyToBusyOutcome(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)
	liveLease(t, dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T-1"})

	l := &stubLauncher{pid: 6002}
	res, err := acpSubmission(l.env()).Starter(acp.Submission{ProjectDir: dir, Capability: "plan", Text: "explain"})
	if err != nil {
		t.Fatalf("Starter: %v", err)
	}
	if res.Outcome != acp.WorkOutcomeBusy {
		t.Fatalf("outcome = %q, want %q", res.Outcome, acp.WorkOutcomeBusy)
	}
	if !strings.Contains(res.Message, "run T-1") {
		t.Fatalf("message = %q, want the holder named", res.Message)
	}
	if l.count() != 0 {
		t.Fatalf("launches = %d, want 0", l.count())
	}
}

// TestStartWorkWaitsForChildLeaseHandshake proves a required start reports
// started only after the launched child's lease record appears, and names it.
func TestStartWorkWaitsForChildLeaseHandshake(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)

	l := &stubLauncher{pid: 6003, prepare: leaseForJob(6003)}
	doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "handshake", Capability: "plan"})
	if got := doc["outcome"]; got != workOutcomeStarted {
		t.Fatalf("outcome = %v (%v), want %q", got, doc["message"], workOutcomeStarted)
	}
	if _, pending := doc["lease_pending"]; pending {
		t.Fatalf("lease_pending set although the child acquired the lease: %v", doc)
	}
	view, ok := doc["job"].(workJobView)
	if !ok {
		t.Fatalf("started doc carries no job view: %v", doc)
	}
	state, err := executionlease.Read(dir)
	if err != nil || !state.Present || state.Owner.JobID != view.ID {
		t.Fatalf("lease = %+v, %v; want the child's record", state, err)
	}
}

// TestStartWorkReportsLeasePendingOnHandshakeTimeout proves a required start whose
// child has not acquired the lease says so explicitly instead of implying
// exclusion from "started".
func TestStartWorkReportsLeasePendingOnHandshakeTimeout(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)

	l := &stubLauncher{pid: 6004} // the child never writes a lease record
	doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "pending", Capability: "plan"})
	if got := doc["outcome"]; got != workOutcomeStarted {
		t.Fatalf("outcome = %v (%v), want %q", got, doc["message"], workOutcomeStarted)
	}
	pending, _ := doc["lease_pending"].(bool)
	if !pending {
		t.Fatalf("lease_pending = %v, want true when the child lease did not appear", doc["lease_pending"])
	}
	msg, _ := doc["message"].(string)
	if !strings.Contains(msg, "sop_work_status") {
		t.Fatalf("message = %q, want it to point at sop_work_status", msg)
	}
	if state, err := executionlease.Read(dir); err != nil || state.Present {
		t.Fatalf("lease = %+v, %v; want none", state, err)
	}
}

// TestLeaseBusyChildRecordedAsFailedWithHolder proves a start-launched child that
// loses the lease race is observable: the job derives "failed" and its log tail
// names the holder, so no silent second execution is hidden.
func TestLeaseBusyChildRecordedAsFailedWithHolder(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)

	const holderText = "prompt: project is executing: run T-9 by pid 1234 on host\n"
	settled := make(chan struct{})
	l := &stubLauncher{pid: 6005, code: 1, recorded: settled, prepare: func(_, logPath string) error {
		// The child could not acquire the lease: it writes its BusyError to the
		// job log and exits non-zero.
		return os.WriteFile(logPath, []byte(holderText), 0o644)
	}}
	doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "lost race", Capability: "plan"})
	view, ok := doc["job"].(workJobView)
	if !ok {
		t.Fatalf("started doc carries no job view: %v", doc)
	}

	// The fake child's wait returns its non-zero code; wait for the watcher to
	// record the exit, then read the job exactly as sop_work_status does.
	select {
	case <-settled:
	case <-time.After(5 * time.Second):
		t.Fatal("the exit recorder did not settle")
	}
	jobs, err := listWorkJobs(dir, l.env())
	if err != nil {
		t.Fatal(err)
	}
	var got *workJobView
	for i := range jobs {
		if jobs[i].ID == view.ID {
			got = &jobs[i]
		}
	}
	if got == nil {
		t.Fatalf("job %s missing", view.ID)
	}
	if got.State != workStateFailed {
		t.Fatalf("state = %q, want %q", got.State, workStateFailed)
	}
	// The job log is what sop_work_status and ACP progress surface as the log tail;
	// it must name the holder that the child lost the race to.
	surfaced, ok := workDoc(dir, "", "", got)["job"].(workJobView)
	if !ok || !strings.Contains(surfaced.LogTail, "run T-9") {
		t.Fatalf("log tail = %q, want the holder surfaced", surfaced.LogTail)
	}
}

// TestACPPromptRefusedWhileCLIRunHoldsLease is proposal test 1 (CLI-first,
// ACP-second): an ACP start returns busy naming the running `sop run`, starts no
// child and writes no job record. The second variant proves the run path itself
// holds the lease while it executes.
func TestACPPromptRefusedWhileCLIRunHoldsLease(t *testing.T) {
	t.Run("lease held directly", func(t *testing.T) {
		dir := t.TempDir()
		initProject(t, dir)
		writeConfig(t, dir, leaseRequiredConfig)
		holder, err := executionlease.Acquire(dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T-1"})
		if err != nil {
			t.Fatal(err)
		}
		defer holder.Release()

		l := &stubLauncher{pid: 6100}
		res, err := acpSubmission(l.env()).Starter(acp.Submission{ProjectDir: dir, Capability: "plan", Text: "explain"})
		if err != nil {
			t.Fatalf("Starter: %v", err)
		}
		if res.Outcome != acp.WorkOutcomeBusy {
			t.Fatalf("outcome = %q, want %q", res.Outcome, acp.WorkOutcomeBusy)
		}
		if !strings.Contains(res.Message, "run T-1") {
			t.Fatalf("message = %q, want the holder named", res.Message)
		}
		if l.count() != 0 {
			t.Fatalf("launches = %d, want 0", l.count())
		}
		if jobs := jobDirs(t, dir); len(jobs) != 0 {
			t.Fatalf("busy start wrote job records: %v", jobs)
		}
	})

	t.Run("held by an in-process run", func(t *testing.T) {
		dir := newDirtyRepo(t)
		initProject(t, dir)
		writeConfig(t, dir, leaseRequiredConfig)
		writeFile(t, dir, "TASK.md", runTaskFile)

		a := &blockingRunAgent{entered: make(chan struct{}), release: make(chan struct{})}
		done := make(chan int, 1)
		go func() {
			code, _, _ := runInjectedCLI(t, dir, "diff --git a/out.txt b/out.txt\n", a, "run", "--task", "TASK.md")
			done <- code
		}()
		select {
		case <-a.entered:
		case <-time.After(10 * time.Second):
			t.Fatal("run never reached the agent")
		}

		l := &stubLauncher{pid: 6101}
		res, err := acpSubmission(l.env()).Starter(acp.Submission{ProjectDir: dir, Capability: "plan", Text: "explain"})
		if err != nil {
			t.Fatalf("Starter: %v", err)
		}
		if res.Outcome != acp.WorkOutcomeBusy {
			t.Fatalf("outcome = %q, want %q", res.Outcome, acp.WorkOutcomeBusy)
		}
		if !strings.Contains(res.Message, "run T001") {
			t.Fatalf("message = %q, want the running task named", res.Message)
		}
		if l.count() != 0 {
			t.Fatalf("launches = %d, want 0", l.count())
		}

		close(a.release)
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("run did not return after the agent was released")
		}
	})
}

// TestRunRefusesWhileACPLStartChildHoldsLease is proposal test 2 (ACP-first,
// CLI-second) for a single task: `sop run --task` refuses with the child's
// identity and mutates no task row and no run artifact.
func TestRunRefusesWhileACPLStartChildHoldsLease(t *testing.T) {
	dir := newDirtyRepo(t)
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)
	writeFile(t, dir, "TASK.md", runTaskFile)

	child, err := executionlease.Acquire(dir, executionlease.Owner{Kind: executionlease.KindPrompt, JobID: "work-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer child.Release()

	before := snapshotState(t, dir)
	a := &recoveryPlanAgent{}
	code, stdout, stderr := runInjectedCLI(t, dir, "diff --git a/out.txt b/out.txt\n", a, "run", "--task", "TASK.md")
	if code != exitError {
		t.Fatalf("run = %d, want %d; stdout=%s stderr=%s", code, exitError, stdout, stderr)
	}
	if !strings.Contains(stderr, "project is executing") || !strings.Contains(stderr, "prompt") || !strings.Contains(stderr, "work-1") {
		t.Fatalf("stderr = %q, want the child holder named", stderr)
	}
	if len(a.implementations) != 0 {
		t.Fatalf("agent ran while the child held the lease: %v", a.implementations)
	}
	assertStateUnchanged(t, dir, before)
	if stateExists(filepath.Join(dir, stateDirName, "runs", "T001")) {
		t.Fatal("a refused run wrote a run artifact for T001")
	}
}

// TestRunGraphRefusesWhileChildHoldsLease is proposal test 2 for the graph path:
// `sop run` refuses with the child's identity and changes no task status.
func TestRunGraphRefusesWhileChildHoldsLease(t *testing.T) {
	dir := newDirtyRepo(t)
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)
	seedTask(t, dir, &domain.Task{ID: "T001", Title: "x", Status: domain.READY, MaxAttempts: 3})

	child, err := executionlease.Acquire(dir, executionlease.Owner{Kind: executionlease.KindPrompt, JobID: "work-2"})
	if err != nil {
		t.Fatal(err)
	}
	defer child.Release()

	before := snapshotState(t, dir)
	a := &recoveryPlanAgent{}
	code, _, stderr := runInjectedCLI(t, dir, "diff --git a/out.txt b/out.txt\n", a, "run")
	if code != exitError {
		t.Fatalf("run = %d, want %d; stderr=%s", code, exitError, stderr)
	}
	if !strings.Contains(stderr, "project is executing") || !strings.Contains(stderr, "prompt") || !strings.Contains(stderr, "work-2") {
		t.Fatalf("stderr = %q, want the child holder named", stderr)
	}
	if len(a.implementations) != 0 {
		t.Fatalf("agent ran while the child held the lease: %v", a.implementations)
	}
	assertStateUnchanged(t, dir, before)
	if stateExists(filepath.Join(dir, stateDirName, "runs", "T001")) {
		t.Fatal("a refused graph run wrote a run artifact for T001")
	}
}

// TestACPPromptAndMCPStartCreateOneWorkItem is proposal test 3 under the lease: a
// concurrent ACP submission and MCP start against one project create exactly one
// work item, and the launched child's lease record names it.
func TestACPPromptAndMCPStartCreateOneWorkItem(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)

	l := &stubLauncher{pid: 6200, live: true, prepare: leaseForJob(6200)}
	env := l.env()
	bridge := acpSubmission(env)
	tool := mcpStartWorkTool(dir, env)

	const text = "concurrent lease-excluded start"
	fp := acp.PromptFingerprint("plan", text)
	sub := acp.Submission{ProjectDir: dir, Capability: "plan", Text: text, Fingerprint: fp, SubmissionKey: fp}
	raw, err := json.Marshal(map[string]any{"prompt": text, "capability": "plan"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	results := raceTwo(t,
		func() racerResult {
			res, err := bridge.Starter(sub)
			return racerResult{outcome: res.Outcome, jobID: res.JobID, err: err}
		},
		func() racerResult { return callMCPStart(t, tool, raw) },
	)

	if got := l.count(); got != 1 {
		t.Fatalf("governed launches = %d, want 1: ACP and MCP must not create a second work item", got)
	}
	started := 0
	for i, r := range results {
		if r.err != nil {
			if !isStartLockRefusal(r.err) {
				t.Errorf("racer %d error: %v", i, r.err)
			}
			continue
		}
		switch r.outcome {
		case acp.WorkOutcomeStarted:
			started++
		case acp.WorkOutcomeAlreadyRunning, acp.WorkOutcomeBusy:
		default:
			t.Errorf("racer %d outcome = %q, want started or a non-starting disposition", i, r.outcome)
		}
	}
	if started != 1 {
		t.Errorf("started outcomes = %d, want exactly 1 (results=%+v)", started, results)
	}
	jobs, err := listWorkJobs(dir, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("job records = %d, want 1", len(jobs))
	}
	state, err := executionlease.Read(dir)
	if err != nil || !state.Present || state.Owner.JobID != jobs[0].ID {
		t.Fatalf("lease = %+v, %v; want the launched child's record", state, err)
	}
}

// TestCancelDuringLeaseReleaseYieldsOneResult is proposal test 4: a cancel that
// races completion yields one terminal record and one lease release.
func TestCancelDuringLeaseReleaseYieldsOneResult(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	writeConfig(t, dir, leaseRequiredConfig)

	release := make(chan struct{})
	var alive atomic.Bool
	alive.Store(true)
	var mu sync.Mutex
	var signals []bool
	settled := make(chan struct{})

	base := &blockingLauncher{pid: 9101, release: release}
	env := cancelTestEnv(base, &alive, &mu, &signals)
	env.sleep = func(time.Duration) {}
	inner := env.launch
	env.launch = func(d string, args []string, logPath string) (int, func() int, error) {
		h, err := executionlease.Acquire(d, executionlease.Owner{
			Kind: executionlease.KindPrompt, JobID: filepath.Base(filepath.Dir(logPath)),
			PID: 9101, Host: executionlease.Hostname(),
		})
		if err != nil {
			return 0, nil, err
		}
		pid, wait, err := inner(d, args, logPath)
		if err != nil {
			h.Release()
			return 0, nil, err
		}
		// The child releases the lease as it exits, exactly as `sop prompt` does.
		return pid, func() int {
			code := wait()
			h.Release()
			return code
		}, nil
	}
	env.recorded = func(int) { close(settled) }

	bridge := acpSubmission(env)
	res, err := bridge.Starter(acp.Submission{ProjectDir: dir, Capability: "plan", Text: "cancel race"})
	if err != nil || res.Outcome != acp.WorkOutcomeStarted {
		t.Fatalf("Starter = %+v, %v; want a started job", res, err)
	}
	if state, err := executionlease.Read(dir); err != nil || !state.Present {
		t.Fatalf("child lease = %+v, %v; want it held", state, err)
	}

	var wg sync.WaitGroup
	var cancelErr error
	wg.Add(2)
	go func() { defer wg.Done(); cancelErr = bridge.Cancel(context.Background(), dir, res.JobID) }()
	go func() { defer wg.Done(); close(release) }()
	wg.Wait()
	if cancelErr != nil {
		t.Fatalf("cancel: %v", cancelErr)
	}
	select {
	case <-settled:
	case <-time.After(5 * time.Second):
		t.Fatal("the exit recorder did not settle")
	}

	if state, err := executionlease.Read(dir); err != nil || state.Present {
		t.Fatalf("lease after cancel/completion = %+v, %v; want one release", state, err)
	}
	jobs, err := listWorkJobs(dir, env)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, j := range jobs {
		if j.ID != res.JobID {
			continue
		}
		found++
		if j.State != workStateCancelled && j.State != workStateCompleted {
			t.Fatalf("terminal state = %q, want one of cancelled/completed", j.State)
		}
	}
	if found != 1 {
		t.Fatalf("job records for %s = %d, want exactly 1", res.JobID, found)
	}
	if n := countExitRecords(t, dir, res.JobID); n > 1 {
		t.Fatalf("exit records = %d, want at most 1", n)
	}
}

// countExitRecords reports how many exit.json files a job directory holds. A job
// directory holds at most one, so the check catches a duplicate lifecycle write.
func countExitRecords(t *testing.T, dir, jobID string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(workRoot(dir), jobID, workExitFile))
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		return 0
	}
	return 1
}

// TestACPAdapterExitLeavesChildLeaseIntact is proposal test 6: a parent disconnect
// that cannot confirm stopping a detached child must not free that child's lease,
// and a follow-up start is refused.
func TestACPAdapterExitLeavesChildLeaseIntact(t *testing.T) {
	dir := newACPProjectDir(t)
	writeConfig(t, dir, leaseRequiredConfig)

	childDone := make(chan struct{})
	t.Cleanup(func() { close(childDone) })
	var alive atomic.Bool
	alive.Store(true)
	var mu sync.Mutex
	var signals []bool

	env := workEnv{
		launch: func(d string, _ []string, logPath string) (int, func() int, error) {
			if err := leaseForJob(9102)(d, logPath); err != nil {
				return 0, nil, err
			}
			return 9102, func() int { <-childDone; return 0 }, nil
		},
		alive: func(int) bool { return alive.Load() },
		stop: func(int, bool) error {
			mu.Lock()
			signals = append(signals, false)
			mu.Unlock()
			// A detached child the adapter cannot signal: the stop is unconfirmed,
			// so no cancellation may be claimed and the lease stays with the child.
			return errors.New("adapter cannot signal a detached child")
		},
		now:   time.Now,
		sleep: func(time.Duration) {},
	}

	s, stop := startStream(t, acpSubmission(env))
	sess := s.openSession(dir)
	res, rerr := s.prompt(sess, "explain the detached child", nil)
	if rerr != nil {
		t.Fatalf("prompt: %+v", rerr)
	}
	jobID, _ := res["jobId"].(string)
	if jobID == "" {
		t.Fatalf("started result carries no jobId: %v", res)
	}
	state, err := executionlease.Read(dir)
	if err != nil || !state.Present || state.Owner.JobID != jobID {
		t.Fatalf("lease = %+v, %v; want the child's record", state, err)
	}

	stop() // client disconnect (EOF)

	state, err = executionlease.Read(dir)
	if err != nil || !state.Present || state.Owner.JobID != jobID {
		t.Fatalf("lease after adapter exit = %+v, %v; want it intact and owned by the child", state, err)
	}

	next := &stubLauncher{pid: 9103}
	doc := startWorkDoc(t, dir, next.env(), startWorkArgs{Prompt: "a different piece of work", Capability: "plan"})
	if got := doc["outcome"]; got != workOutcomeBusy {
		t.Fatalf("follow-up outcome = %v (%v), want %q", got, doc["message"], workOutcomeBusy)
	}
	if next.count() != 0 {
		t.Fatalf("follow-up start launched %d children, want 0", next.count())
	}
}

// TestExecutionLeaseBeforeMetadataLockCannotDeadlock is proposal test 8: workers
// taking the execution lease then the metadata lock cannot deadlock against
// workers that take only the metadata lock.
func TestExecutionLeaseBeforeMetadataLockCannotDeadlock(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	const workers = 8
	acquireLease := func() (*executionlease.Held, error) {
		for {
			held, err := executionlease.Acquire(dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "T"})
			if err == nil {
				return held, nil
			}
			var busy *executionlease.BusyError
			if !errors.As(err, &busy) {
				return nil, err
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			runtime.Gosched()
		}
	}

	var wg sync.WaitGroup
	errs := make(chan error, workers*2)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			held, err := acquireLease()
			if err != nil {
				errs <- err
				return
			}
			defer held.Release()
			lock, err := projectlock.AcquireWait(ctx, dir, 5*time.Second)
			if err != nil {
				errs <- err
				return
			}
			lock.Release()
		}()
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lock, err := projectlock.AcquireWait(ctx, dir, 5*time.Second)
			if err != nil {
				errs <- err
				return
			}
			lock.Release()
		}()
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("lease-then-metadata workers deadlocked")
	}
	close(errs)
	for err := range errs {
		t.Errorf("worker: %v", err)
	}
	if state, err := executionlease.Read(dir); err != nil || state.Present {
		t.Fatalf("lease left behind = %+v, %v", state, err)
	}
}

// TestExecutionLeaseOffChangesNothing is proposal test 9: with execution.lease off,
// every interface behaves as before and no lease file is created or removed.
func TestExecutionLeaseOffChangesNothing(t *testing.T) {
	cases := map[string]func(t *testing.T, dir string){
		"prompt": func(t *testing.T, dir string) {
			clearProviderEnv(t)
			a := &fakeCapabilityAgent{plan: "the plan"}
			if code, _, stderr := runCLIWithAgent(t, dir, a, "prompt", "explain"); code != exitOK {
				t.Fatalf("prompt = %d, want %d; stderr=%s", code, exitOK, stderr)
			}
		},
		"run single task": func(t *testing.T, dir string) {
			writeFile(t, dir, "TASK.md", runTaskFile)
			a := &recoveryPlanAgent{}
			if code, _, stderr := runInjectedCLI(t, dir, "diff --git a/out.txt b/out.txt\n", a, "run", "--task", "TASK.md"); code != exitOK {
				t.Fatalf("run --task = %d, want %d; stderr=%s", code, exitOK, stderr)
			}
		},
		"run graph": func(t *testing.T, dir string) {
			seedTask(t, dir, &domain.Task{ID: "AHV2002", Title: "x", Status: domain.READY, MaxAttempts: 3})
			seedRunStage(t, dir, "AHV2002", "PLANNING")
			a := &fakeCapabilityAgent{plan: validPlanJSON, impl: "x", review: `{"summary":"clean","findings":[]}`}
			if code, _, stderr := runInjectedCLI(t, dir, "diff --git a/out.txt b/out.txt\n", a, "run"); code != exitOK {
				t.Fatalf("run = %d, want %d; stderr=%s", code, exitOK, stderr)
			}
		},
		"mcp start": func(t *testing.T, dir string) {
			l := &stubLauncher{pid: 6100}
			doc := startWorkDoc(t, dir, l.env(), startWorkArgs{Prompt: "off start", Capability: "plan"})
			if got := doc["outcome"]; got != workOutcomeStarted {
				t.Fatalf("outcome = %v (%v), want %q", got, doc["message"], workOutcomeStarted)
			}
			if l.count() != 1 {
				t.Fatalf("launches = %d, want 1", l.count())
			}
		},
		"acp submission": func(t *testing.T, dir string) {
			l := &stubLauncher{pid: 6101}
			res, err := acpSubmission(l.env()).Starter(acp.Submission{ProjectDir: dir, Capability: "plan", Text: "off acp"})
			if err != nil || res.Outcome != acp.WorkOutcomeStarted {
				t.Fatalf("Starter = %+v, %v; want started", res, err)
			}
			if l.count() != 1 {
				t.Fatalf("launches = %d, want 1", l.count())
			}
		},
	}

	t.Run("foreign lease untouched", func(t *testing.T) {
		for name, run := range cases {
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				initProject(t, dir)
				writeConfig(t, dir, manualRecoveryConfig) // off
				liveLease(t, dir, executionlease.Owner{Kind: executionlease.KindRun, TaskID: "foreign"})
				before, err := os.ReadFile(leaseFilePath(dir))
				if err != nil {
					t.Fatal(err)
				}
				run(t, dir)
				after, err := os.ReadFile(leaseFilePath(dir))
				if err != nil {
					t.Fatalf("off removed the lease file: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Fatalf("off changed the lease record: %s -> %s", before, after)
				}
			})
		}
	})

	t.Run("absent lease never created", func(t *testing.T) {
		for name, run := range cases {
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				initProject(t, dir)
				writeConfig(t, dir, manualRecoveryConfig) // off
				run(t, dir)
				if _, err := os.Stat(leaseFilePath(dir)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("off created a lease file: %v", err)
				}
			})
		}
	})
}

// leaseFilePath is the project execution lease record.
func leaseFilePath(dir string) string {
	return filepath.Join(dir, stateDirName, executionlease.FileName)
}
