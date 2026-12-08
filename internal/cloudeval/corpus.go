package cloudeval

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imhttran/agentic-sop/internal/evaltarget"
)

// ManifestFile is the frozen manifest file name.
const ManifestFile = "manifest.json"

// CorpusHashFile is the frozen corpus hash file name.
const CorpusHashFile = "CORPUS.sha256"

// HashBytes returns the hex sha256 of b.
func HashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// HashFile returns the hex sha256 of one file.
func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashTree hashes every regular file under root (including hidden test files)
// and returns the per-file map plus a canonical tree digest. Paths are
// slash-separated and relative to root. .git directories are ignored.
func HashTree(root string) (map[string]string, string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("corpus: %s is not a regular file", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		hash, err := HashFile(path)
		if err != nil {
			return err
		}
		files[rel] = hash
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	paths := make([]string, 0, len(files))
	for rel := range files {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, rel := range paths {
		fmt.Fprintf(h, "%s\x00%s\n", rel, files[rel])
	}
	return files, hex.EncodeToString(h.Sum(nil)), nil
}

// Freeze computes the manifest from the current corpus files. It does not write
// anything; WriteFreeze writes manifest.json and CORPUS.sha256.
func Freeze(root string) (Manifest, error) {
	m := Manifest{
		Version:    1,
		Fixtures:   map[string]FixtureManifest{},
		Workloads:  map[string]string{},
		References: map[string]string{},
		Splits:     map[Stage][]string{},
	}
	fixtures, err := fixtureDirs(root)
	if err != nil {
		return Manifest{}, err
	}
	for _, dir := range fixtures {
		files, tree, err := HashTree(dir)
		if err != nil {
			return Manifest{}, fmt.Errorf("corpus: fixture %s: %w", filepath.Base(dir), err)
		}
		commit, err := materializedCommit(dir)
		if err != nil {
			return Manifest{}, fmt.Errorf("corpus: fixture %s: %w", filepath.Base(dir), err)
		}
		m.Fixtures[filepath.Base(dir)] = FixtureManifest{
			TreeSHA256:         tree,
			MaterializedCommit: commit,
			Files:              files,
		}
	}
	if err := hashJSONDir(filepath.Join(root, "workloads"), m.Workloads, func(raw []byte) (string, error) {
		var w Workload
		if err := json.Unmarshal(raw, &w); err != nil {
			return "", err
		}
		if w.ID == "" || w.Stage == "" {
			return "", fmt.Errorf("workload missing id or stage")
		}
		m.Splits[w.Stage] = append(m.Splits[w.Stage], w.ID)
		return w.ID, nil
	}); err != nil {
		return Manifest{}, err
	}
	if err := hashJSONDir(filepath.Join(root, "reference"), m.References, func(raw []byte) (string, error) {
		var r Reference
		if err := json.Unmarshal(raw, &r); err != nil {
			return "", err
		}
		if r.ID == "" {
			return "", fmt.Errorf("reference missing id")
		}
		return r.ID, nil
	}); err != nil {
		return Manifest{}, err
	}
	for stage := range m.Splits {
		sort.Strings(m.Splits[stage])
	}
	pricing := filepath.Join(root, "pricing.json")
	if _, err := os.Stat(pricing); err == nil {
		hash, err := HashFile(pricing)
		if err != nil {
			return Manifest{}, err
		}
		m.PricingSHA256 = hash
	}
	return m, nil
}

// WriteFreeze writes manifest.json and CORPUS.sha256 for the frozen corpus.
func WriteFreeze(root string) (Manifest, error) {
	m, err := Freeze(root)
	if err != nil {
		return Manifest{}, err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(filepath.Join(root, ManifestFile), raw, 0o644); err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(root, CorpusHashFile), []byte(HashBytes(raw)+"\n"), 0o644); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// VerifyCorpus verifies the manifest hash, every fixture tree hash, every
// workload and reference hash, the split membership, and the pricing hash. It
// does not run git; VerifyMaterialization checks the recorded commit identities.
func VerifyCorpus(root string) (Manifest, error) {
	raw, err := os.ReadFile(filepath.Join(root, ManifestFile))
	if err != nil {
		return Manifest{}, fmt.Errorf("corpus: read manifest: %w", err)
	}
	hashRaw, err := os.ReadFile(filepath.Join(root, CorpusHashFile))
	if err != nil {
		return Manifest{}, fmt.Errorf("corpus: read %s: %w", CorpusHashFile, err)
	}
	if got, want := strings.TrimSpace(string(hashRaw)), HashBytes(raw); got != want {
		return Manifest{}, fmt.Errorf("corpus: manifest hash mismatch: %s != %s", got, want)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("corpus: parse manifest: %w", err)
	}
	fixtures, err := fixtureDirs(root)
	if err != nil {
		return Manifest{}, err
	}
	if len(fixtures) != len(m.Fixtures) {
		return Manifest{}, fmt.Errorf("corpus: fixture count %d != manifest %d", len(fixtures), len(m.Fixtures))
	}
	for _, dir := range fixtures {
		id := filepath.Base(dir)
		want, ok := m.Fixtures[id]
		if !ok {
			return Manifest{}, fmt.Errorf("corpus: fixture %s is not in the manifest", id)
		}
		files, tree, err := HashTree(dir)
		if err != nil {
			return Manifest{}, err
		}
		if tree != want.TreeSHA256 {
			return Manifest{}, fmt.Errorf("corpus: fixture %s tree hash mismatch", id)
		}
		if len(files) != len(want.Files) {
			return Manifest{}, fmt.Errorf("corpus: fixture %s file count changed", id)
		}
		for rel, hash := range files {
			if want.Files[rel] != hash {
				return Manifest{}, fmt.Errorf("corpus: fixture %s file %s changed", id, rel)
			}
		}
	}
	workloads := map[string]string{}
	if err := hashJSONDir(filepath.Join(root, "workloads"), workloads, func(raw []byte) (string, error) {
		var w Workload
		if err := json.Unmarshal(raw, &w); err != nil {
			return "", err
		}
		return w.ID, nil
	}); err != nil {
		return Manifest{}, err
	}
	if !equalStringMap(workloads, m.Workloads) {
		return Manifest{}, fmt.Errorf("corpus: workload hashes changed")
	}
	references := map[string]string{}
	if err := hashJSONDir(filepath.Join(root, "reference"), references, func(raw []byte) (string, error) {
		var r Reference
		if err := json.Unmarshal(raw, &r); err != nil {
			return "", err
		}
		return r.ID, nil
	}); err != nil {
		return Manifest{}, err
	}
	if !equalStringMap(references, m.References) {
		return Manifest{}, fmt.Errorf("corpus: reference hashes changed")
	}
	if m.PricingSHA256 != "" {
		hash, err := HashFile(filepath.Join(root, "pricing.json"))
		if err != nil {
			return Manifest{}, err
		}
		if hash != m.PricingSHA256 {
			return Manifest{}, fmt.Errorf("corpus: pricing hash changed")
		}
	}
	return m, nil
}

// VerifyMaterialization re-materializes every fixture and compares its
// deterministic commit identity to the manifest.
func VerifyMaterialization(root string) error {
	m, err := VerifyCorpus(root)
	if err != nil {
		return err
	}
	fixtures, err := fixtureDirs(root)
	if err != nil {
		return err
	}
	for _, dir := range fixtures {
		id := filepath.Base(dir)
		commit, err := materializedCommit(dir)
		if err != nil {
			return fmt.Errorf("corpus: materialize %s: %w", id, err)
		}
		if want := m.Fixtures[id].MaterializedCommit; want != "" && commit != want {
			return fmt.Errorf("corpus: fixture %s commit %s != manifest %s", id, commit, want)
		}
	}
	return nil
}

// LoadCorpus verifies and loads the frozen corpus.
func LoadCorpus(root string) (*Corpus, error) {
	m, err := VerifyCorpus(root)
	if err != nil {
		return nil, err
	}
	c := &Corpus{
		Root:       root,
		Digest:     readCorpusDigest(root),
		Manifest:   m,
		Fixtures:   map[string]Fixture{},
		Workloads:  map[string]Workload{},
		References: map[string]Reference{},
	}
	fixtures, err := fixtureDirs(root)
	if err != nil {
		return nil, err
	}
	for _, dir := range fixtures {
		var f Fixture
		if err := readJSON(filepath.Join(dir, "fixture.json"), &f); err != nil {
			return nil, err
		}
		if f.ID == "" {
			f.ID = filepath.Base(dir)
		}
		c.Fixtures[f.ID] = f
	}
	if err := loadJSONDir(filepath.Join(root, "workloads"), func(raw []byte) error {
		var w Workload
		if err := json.Unmarshal(raw, &w); err != nil {
			return err
		}
		c.Workloads[w.ID] = w
		return nil
	}); err != nil {
		return nil, err
	}
	if err := loadJSONDir(filepath.Join(root, "reference"), func(raw []byte) error {
		var r Reference
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		c.References[r.ID] = r
		return nil
	}); err != nil {
		return nil, err
	}
	prices, err := LoadPrices(filepath.Join(root, "pricing.json"))
	if err != nil {
		return nil, err
	}
	c.Prices = prices
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func readCorpusDigest(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, CorpusHashFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func (c *Corpus) validate() error {
	for id, w := range c.Workloads {
		if w.Stage != StageSmoke && w.Stage != StageScreening && w.Stage != StageHeldout {
			return fmt.Errorf("corpus: workload %s has unknown stage %q", id, w.Stage)
		}
		if _, ok := c.Fixtures[w.Fixture]; !ok {
			return fmt.Errorf("corpus: workload %s names unknown fixture %s", id, w.Fixture)
		}
		r, ok := c.References[id]
		if !ok {
			return fmt.Errorf("corpus: workload %s has no frozen reference", id)
		}
		if r.Kind != w.Acceptance.Kind {
			return fmt.Errorf("corpus: workload %s kind %q != reference %q", id, w.Acceptance.Kind, r.Kind)
		}
	}
	for stage, ids := range c.Manifest.Splits {
		for _, id := range ids {
			w, ok := c.Workloads[id]
			if !ok {
				return fmt.Errorf("corpus: split %s names unknown workload %s", stage, id)
			}
			if w.Stage != stage {
				return fmt.Errorf("corpus: split %s contains workload %s of stage %s", stage, id, w.Stage)
			}
		}
	}
	return nil
}

// WorkloadsForStage returns the workloads for stage in deterministic ID order.
// A non-held-out stage can never read a held-out workload.
func (c *Corpus) WorkloadsForStage(stage Stage) ([]Workload, error) {
	ids, ok := c.Manifest.Splits[stage]
	if !ok {
		return nil, fmt.Errorf("corpus: no split %q", stage)
	}
	out := make([]Workload, 0, len(ids))
	for _, id := range ids {
		w, ok := c.Workloads[id]
		if !ok {
			return nil, fmt.Errorf("corpus: workload %s missing", id)
		}
		if stage != StageHeldout && w.Stage == StageHeldout {
			return nil, fmt.Errorf("corpus: held-out workload %s sealed from stage %s", id, stage)
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Materialize copies one fixture into dest, excluding hidden files, and commits
// it with pinned metadata so its identity is reproducible.
func Materialize(root, fixtureID, dest string) (string, error) {
	dir := filepath.Join(root, "fixtures", fixtureID)
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("corpus: fixture %s: %w", fixtureID, err)
	}
	if err := copyVisibleTree(dir, dest); err != nil {
		return "", err
	}
	return gitCommit(dest)
}

func materializedCommit(fixtureDir string) (string, error) {
	tmp, err := os.MkdirTemp("", "cloudfix-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := copyVisibleTree(fixtureDir, tmp); err != nil {
		return "", err
	}
	return gitCommit(tmp)
}

func copyVisibleTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if d.IsDir() {
			if d.Name() == "hidden" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(filepath.Join(dst, rel), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

func gitCommit(dir string) (string, error) {
	run := func(args ...string) (string, error) {
		res, err := evaltarget.RunChild(context.Background(), evaltarget.CommandRequest{
			Argv: append([]string{"git"}, args...),
			Dir:  dir,
			Root: dir,
			Env: append(os.Environ(),
				"GIT_CONFIG_NOSYSTEM=1",
				"GIT_CONFIG_GLOBAL="+os.DevNull,
				"GIT_AUTHOR_NAME=cloud-model-eval",
				"GIT_AUTHOR_EMAIL=eval@example.invalid",
				"GIT_COMMITTER_NAME=cloud-model-eval",
				"GIT_COMMITTER_EMAIL=eval@example.invalid",
				"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z",
				"GIT_COMMITTER_DATE=2000-01-01T00:00:00Z",
			),
		})
		if err != nil || res.Exit != 0 {
			return "", fmt.Errorf("git %s: exit %d: %s", strings.Join(args, " "), res.Exit, strings.TrimSpace(res.Output))
		}
		return strings.TrimSpace(res.Output), nil
	}
	if _, err := run("init", "-q"); err != nil {
		return "", err
	}
	if _, err := run("symbolic-ref", "HEAD", "refs/heads/main"); err != nil {
		return "", err
	}
	if _, err := run("add", "-A"); err != nil {
		return "", err
	}
	if _, err := run("commit", "-q", "-m", "fixture baseline"); err != nil {
		return "", err
	}
	return run("rev-parse", "HEAD")
}

func fixtureDirs(root string) ([]string, error) {
	base := filepath.Join(root, "fixtures")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, fmt.Errorf("corpus: read fixtures: %w", err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(base, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "fixture.json")); err != nil {
			continue
		}
		out = append(out, dir)
	}
	sort.Strings(out)
	return out, nil
}

func hashJSONDir(dir string, out map[string]string, id func([]byte) (string, error)) error {
	return loadJSONDir(dir, func(raw []byte) error {
		key, err := id(raw)
		if err != nil {
			return err
		}
		if _, exists := out[key]; exists {
			return fmt.Errorf("corpus: duplicate id %s in %s", key, dir)
		}
		out[key] = HashBytes(raw)
		return nil
	})
}

func loadJSONDir(dir string, fn func([]byte) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("corpus: read %s: %w", dir, err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if err := fn(raw); err != nil {
			return fmt.Errorf("corpus: %s: %w", name, err)
		}
	}
	return nil
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("corpus: parse %s: %w", path, err)
	}
	return nil
}

func equalStringMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
