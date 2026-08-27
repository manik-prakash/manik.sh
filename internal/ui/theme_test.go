package ui

import "testing"

func TestThemeSlugsAreUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, th := range themes {
		if seen[th.Slug] {
			t.Fatalf("duplicate theme slug: %s", th.Slug)
		}
		seen[th.Slug] = true
	}
}

func TestThemeCountWithinCuratedRange(t *testing.T) {
	if len(themes) < 10 || len(themes) > 15 {
		t.Fatalf("expected 10-15 curated themes, got %d", len(themes))
	}
}

func TestThemeBySlugPrefixMatches(t *testing.T) {
	got, ok := themeBySlug("drac")
	if !ok || got.Slug != "dracula" {
		t.Fatalf("expected prefix match 'drac' -> dracula, got %+v ok=%v", got, ok)
	}
}

func TestThemeBySlugUnknownFails(t *testing.T) {
	if _, ok := themeBySlug("nonexistent-theme"); ok {
		t.Fatalf("expected no match for a nonexistent theme")
	}
}

func TestDefaultThemeIsTeal(t *testing.T) {
	if got := defaultTheme().Slug; got != "teal" {
		t.Fatalf("expected default theme 'teal', got %s", got)
	}
}
