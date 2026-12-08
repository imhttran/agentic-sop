package cloudeval

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMergeEnvRemovesInheritedDuplicates(t *testing.T) {
	got := mergeEnv([]string{"A=1", "B=2", "A=3"}, map[string]string{"A": "9"})
	countA := 0
	foundB := false
	for _, kv := range got {
		if strings.HasPrefix(kv, "A=") {
			countA++
			if kv != "A=9" {
				t.Fatalf("A value = %q, want A=9", kv)
			}
		}
		if kv == "B=2" {
			foundB = true
		}
	}
	if countA != 1 {
		t.Fatalf("A appeared %d times, want exactly one override", countA)
	}
	if !foundB {
		t.Fatal("unrelated inherited value B=2 was dropped")
	}
}

func TestExecLifecyclePinsClassEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	script := "#!/bin/sh\n" +
		"printf '%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\\n' " +
		"\"$SOP_AGENT_HARNESS\" \"$SOP_MODEL_SMALL_PROVIDER\" \"$SOP_MODEL_MEDIUM_PROVIDER\" \"$SOP_MODEL_LARGE_PROVIDER\" " +
		"\"$SOP_MODEL_SMALL_LOCALITY\" \"$SOP_MODEL_MEDIUM_LOCALITY\" \"$SOP_MODEL_LARGE_LOCALITY\" " +
		"\"$SOP_MODEL_SMALL_NAME\" \"$SOP_MODEL_MEDIUM_NAME\" \"$SOP_MODEL_LARGE_NAME\" " +
		"\"$SOP_AGENT_MAX_REQUESTS\" \"$SOP_AGENT_MAX_TOTAL_TOKENS\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	// Inherited conflicting values must not win over the evaluation pins.
	t.Setenv("SOP_AGENT_HARNESS", "command")
	t.Setenv("SOP_MODEL_MEDIUM_PROVIDER", "openai_compatible")
	t.Setenv("SOP_MODEL_MEDIUM_LOCALITY", "local")
	t.Setenv("SOP_MODEL_MEDIUM_NAME", "inherited-model")

	w := Workload{Prompt: "x", Fixture: "fx-go-httpclient", Limits: Limits{Requests: 8, InputTokens: 100000, OutputTokens: 25000}}
	res, err := ExecLifecycle{SOPBinary: bin, Endpoint: "http://127.0.0.1:11434", Model: "beam:cloud", Corpus: laneAValidationCorpus(t)}.Run(
		context.Background(), w, work, scriptedGen{model: "beam:cloud", fn: canned("{}")})
	if err != nil {
		t.Fatal(err)
	}
	want := "tool|ollama|ollama|ollama|cloud|cloud|cloud|beam:cloud|beam:cloud|beam:cloud|8|125000"
	if !strings.Contains(res.Output, want) {
		t.Fatalf("child env = %q, want %q", res.Output, want)
	}
}

func TestExecLifecycleUsesPinnedChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf PINNED\\n\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := ExecLifecycle{SOPBinary: bin, Model: "beam:cloud", Corpus: laneAValidationCorpus(t)}.Run(
		context.Background(), Workload{Prompt: "x", Fixture: "fx-go-httpclient"}, work, scriptedGen{model: "beam:cloud", fn: canned("{}")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Output, "PINNED") {
		t.Fatalf("pinned child did not run: output=%q", res.Output)
	}
}

func TestExecLifecyclePreservesChildExitAndOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	script := "#!/bin/sh\nprintf '{\"tokens\":{\"m\":{\"calls\":1,\"input\":10,\"output\":5}}}'\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := ExecLifecycle{SOPBinary: bin, Model: "beam:cloud", Corpus: laneAValidationCorpus(t)}.Run(
		context.Background(), Workload{Prompt: "x", Fixture: "fx-go-httpclient"}, work, scriptedGen{model: "beam:cloud", fn: canned("{}")})
	if err == nil {
		t.Fatal("want an error for a non-zero child exit")
	}
	if res.ChildExit != 1 {
		t.Fatalf("child exit = %d, want 1", res.ChildExit)
	}
	if !strings.Contains(res.ChildOutput, "tokens") {
		t.Fatalf("child output not preserved: %q", res.ChildOutput)
	}
}
