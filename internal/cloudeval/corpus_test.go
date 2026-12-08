package cloudeval

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCorpusIsFrozen(t *testing.T) {
	c := testCorpus(t)
	if got, want := len(c.Fixtures), 17; got != want {
		t.Fatalf("fixtures = %d, want %d", got, want)
	}
	if got, want := len(c.Workloads), 29; got != want {
		t.Fatalf("workloads = %d, want %d", got, want)
	}
	if got, want := len(c.References), 29; got != want {
		t.Fatalf("references = %d, want %d", got, want)
	}
	for stage, want := range map[Stage]int{StageSmoke: 3, StageScreening: 14, StageHeldout: 12} {
		if got := len(c.Manifest.Splits[stage]); got != want {
			t.Errorf("split %s = %d, want %d", stage, got, want)
		}
	}
	for _, model := range approvedModels {
		if _, ok := c.Prices.PriceFor(model); !ok {
			t.Errorf("approved model %s has no price row", model)
		}
	}
	if _, ok := c.Prices.PriceFor("gpt-oss:120b"); ok {
		t.Error("bare gpt-oss:120b must not be silently priced as the cloud baseline")
	}
}

func TestHeldoutIsSealed(t *testing.T) {
	c := testCorpus(t)
	smoke, err := c.WorkloadsForStage(StageSmoke)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range smoke {
		if w.Stage == StageHeldout {
			t.Fatalf("smoke stage exposed held-out workload %s", w.ID)
		}
	}
	held, err := c.WorkloadsForStage(StageHeldout)
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 12 {
		t.Fatalf("held-out = %d, want 12", len(held))
	}
	for _, w := range held {
		if w.Stage != StageHeldout {
			t.Fatalf("held-out stage contains %s of stage %s", w.ID, w.Stage)
		}
	}
}

func TestCorpusTamperIsDetected(t *testing.T) {
	root := filepath.Join("..", "..", "evals", "cloud-model")
	tmp := t.TempDir()
	dst := filepath.Join(tmp, "corpus")
	if out, err := exec.Command("cp", "-R", root, dst).CombinedOutput(); err != nil {
		t.Fatalf("copy corpus: %v: %s", err, out)
	}
	path := filepath.Join(dst, "workloads", "SMK-IMP-01.json")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("\n")
	_ = f.Close()
	if _, err := VerifyCorpus(dst); err == nil {
		t.Fatal("tampered workload was accepted")
	}
}

func TestMaterializeIsDeterministic(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := filepath.Join("..", "..", "evals", "cloud-model")
	c := testCorpus(t)
	first := filepath.Join(t.TempDir(), "a")
	second := filepath.Join(t.TempDir(), "b")
	commitA, err := Materialize(root, "fx-go-httpclient", first)
	if err != nil {
		t.Fatal(err)
	}
	commitB, err := Materialize(root, "fx-go-httpclient", second)
	if err != nil {
		t.Fatal(err)
	}
	if commitA != commitB {
		t.Fatalf("materialized commits differ: %s != %s", commitA, commitB)
	}
	if want := c.Manifest.Fixtures["fx-go-httpclient"].MaterializedCommit; commitA != want {
		t.Fatalf("commit %s != manifest %s", commitA, want)
	}
	if _, err := os.Stat(filepath.Join(first, "hidden")); !os.IsNotExist(err) {
		t.Fatal("hidden tests must not be materialized")
	}
}

func TestVerifyMaterialization(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	if err := VerifyMaterialization(filepath.Join("..", "..", "evals", "cloud-model")); err != nil {
		t.Fatal(err)
	}
}

func TestPricingCost(t *testing.T) {
	c := testCorpus(t)
	cost, unavailable := c.Prices.Cost("beam:cloud", 1_000_000, nil, 1_000_000)
	if unavailable {
		t.Fatal("beam:cloud must be priced")
	}
	if diff := cost - 0.525; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("cost = %.6f, want 0.525", cost)
	}
	cached := 500_000
	cost, unavailable = c.Prices.Cost("beam:cloud", 1_000_000, &cached, 1_000_000)
	if unavailable {
		t.Fatal("beam:cloud must be priced")
	}
	if diff := cost - 0.47; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("cached cost = %.6f, want 0.47", cost)
	}
	if _, unavailable := c.Prices.Cost("unknown:model", 1, nil, 1); !unavailable {
		t.Fatal("unknown model must be unmeasurable, not free")
	}
}
