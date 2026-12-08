package skill

import (
	"os"
	"strings"
	"testing"
)

// TestCoreCatalogPreservesCapabilityBoundaries proves the smaller default install keeps
// the governed boundary: exactly one core command may map to implement, and test design
// remains a read-only capability it shares with the full-install alias.
func TestCoreCatalogPreservesCapabilityBoundaries(t *testing.T) {
	implement := 0
	for _, c := range Commands {
		if c.Tier != TierCore {
			continue
		}
		if c.Capability == "implement" {
			implement++
			if c.Name != "sop-implement" {
				t.Errorf("the core tier maps implement via %q, want sop-implement", c.Name)
			}
		}
		if c.Capability == "design_tests" {
			t.Errorf("the core tier must not add a second design_tests entry point: %q", c.Name)
		}
	}
	if implement != 1 {
		t.Errorf("the core tier maps implement %d times, want exactly once", implement)
	}
	if !ReadOnlyCapabilities["design_tests"] {
		t.Error("design_tests must remain read-only")
	}
	for _, c := range Commands {
		if c.Name == "sop-test" && c.Capability != "design_tests" {
			t.Errorf("sop-test maps %q, want design_tests", c.Capability)
		}
	}
}

// TestCatalogMatchesTheCommandSurface proves the installer catalog and the Go command
// surface describe the same skills in the same tiers. Both installers read the catalog,
// while the validators and this package work from Commands, so drift would install a
// different surface than the one the build validates.
func TestCatalogMatchesTheCommandSurface(t *testing.T) {
	data, err := os.ReadFile("../../scripts/install/skill-catalog.txt")
	if err != nil {
		t.Fatalf("read the installer catalog: %v", err)
	}

	wantTier := map[string]Tier{}
	for _, c := range Commands {
		wantTier[c.Name] = c.Tier
	}

	knownTiers := map[Tier]bool{
		TierCore:     true,
		TierAlias:    true,
		TierRAG:      true,
		TierOptional: true,
	}

	seen := map[string]bool{}
	for lineNo, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Errorf("catalog line %d: want \"<tier> <skill>\", got %q", lineNo+1, line)
			continue
		}
		tier := Tier(fields[0])
		name := fields[1]
		if !knownTiers[tier] {
			t.Errorf("catalog line %d: unknown tier %q", lineNo+1, tier)
		}
		if seen[name] {
			t.Errorf("catalog line %d: duplicate skill %q", lineNo+1, name)
			continue
		}
		seen[name] = true
		want, ok := wantTier[name]
		if !ok {
			t.Errorf("catalog line %d: %q is not in the command surface", lineNo+1, name)
			continue
		}
		if want != tier {
			t.Errorf("catalog says %q is tier %q; the command surface says %q", name, tier, want)
		}
	}

	for name := range wantTier {
		if !seen[name] {
			t.Errorf("the installer catalog is missing %q", name)
		}
	}

	// The published tiers are the contract the installers and documentation promise.
	for _, tc := range []struct {
		tier Tier
		want int
	}{
		{TierCore, 11},
		{TierAlias, 5},
		{TierRAG, 4},
		{TierOptional, 4},
	} {
		if got := len(NamesWithTier(tc.tier)); got != tc.want {
			t.Errorf("tier %q has %d commands, want %d", tc.tier, got, tc.want)
		}
	}
	if got := len(FullNames()); got != len(Commands) {
		t.Errorf("FullNames returns %d commands, want %d", got, len(Commands))
	}
}
