package cloudeval

import (
	"path/filepath"
	"reflect"
	"testing"
)

const (
	v1Digest = "4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09"
	v2Digest = "69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b"
)

func TestV2RevisionOnlyChangesD1(t *testing.T) {
	v1, err := LoadCorpus(filepath.Join("..", "..", "evals", "cloud-model"))
	if err != nil {
		t.Fatal(err)
	}
	v2, err := LoadCorpus(filepath.Join("..", "..", "evals", "cloud-model-v2"))
	if err != nil {
		t.Fatal(err)
	}
	if v1.Digest != v1Digest {
		t.Fatalf("v1 digest = %s, want %s", v1.Digest, v1Digest)
	}
	if v2.Digest != v2Digest {
		t.Fatalf("v2 digest = %s, want %s", v2.Digest, v2Digest)
	}
	d1 := v2.Workloads["SMK-IMP-01"]
	want := Limits{Requests: 24, InputTokens: 150000, OutputTokens: 40000, WallClockSeconds: 1800}
	if d1.Limits != want {
		t.Fatalf("v2 D1 limits = %+v, want %+v", d1.Limits, want)
	}
	if v1.Workloads["SMK-IMP-01"].Limits.Requests != 8 {
		t.Fatal("v1 D1 request limit changed")
	}
	for id, w := range v1.Workloads {
		if id == "SMK-IMP-01" {
			continue
		}
		if !reflect.DeepEqual(w, v2.Workloads[id]) {
			t.Fatalf("workload %s changed between revisions", id)
		}
	}
	if len(v1.References) != len(v2.References) {
		t.Fatal("reference count changed")
	}
	for id, r := range v1.References {
		if !reflect.DeepEqual(r, v2.References[id]) {
			t.Fatalf("reference %s changed between revisions", id)
		}
	}
	if len(v1.Fixtures) != len(v2.Fixtures) {
		t.Fatal("fixture count changed")
	}
	for id, f := range v1.Fixtures {
		if !reflect.DeepEqual(f, v2.Fixtures[id]) {
			t.Fatalf("fixture %s changed between revisions", id)
		}
	}
	if !reflect.DeepEqual(v1.Prices, v2.Prices) {
		t.Fatal("pricing changed between revisions")
	}
	if !reflect.DeepEqual(v1.Manifest.Splits, v2.Manifest.Splits) {
		t.Fatal("split changed between revisions")
	}
}

func TestSelectWorkloadsIsDeterministicAndExact(t *testing.T) {
	all := []Workload{{ID: "B"}, {ID: "A"}, {ID: "C"}}
	got, err := selectWorkloads(all, []string{"C", "A"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "A" || got[1].ID != "C" {
		t.Fatalf("selection = %+v, want A,C", got)
	}
	if _, err := selectWorkloads(all, []string{"A", "Z"}); err == nil {
		t.Fatal("an unknown workload must be rejected")
	}
}
