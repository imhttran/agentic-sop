package main

import "testing"

func TestStageRefusedWithoutAuthorization(t *testing.T) {
	t.Setenv("SOP_CLOUD_EVAL_AUTHORIZED", "")
	if code := run([]string{"-stage", "smoke"}); code != 3 {
		t.Fatalf("exit = %d, want 3 (refused)", code)
	}
	if code := run([]string{"-stage", "smoke", "-allow-live"}); code != 3 {
		t.Fatalf("exit = %d, want 3 without SOP_CLOUD_EVAL_AUTHORIZED", code)
	}
}

func TestVerifyCorpus(t *testing.T) {
	if code := run([]string{"-verify", "-corpus", "../../evals/cloud-model"}); code != 0 {
		t.Fatalf("verify exit = %d, want 0", code)
	}
}

func TestNoModeIsUsageError(t *testing.T) {
	if code := run(nil); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
