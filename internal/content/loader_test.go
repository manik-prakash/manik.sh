package content

import (
	"strings"
	"testing"

	"github.com/adrg/frontmatter"
)

func TestExperiencesLoadCountAndOrder(t *testing.T) {
	exp := Experiences()
	if len(exp) != 6 {
		t.Fatalf("expected 6 experience entries, got %d", len(exp))
	}
	if exp[0].Slug != "arcon" {
		t.Fatalf("expected first experience entry to be arcon, got %s", exp[0].Slug)
	}
	if exp[0].Body == "" {
		t.Fatalf("expected experience body to be populated")
	}
}

func TestProjectsHaveRequiredLinks(t *testing.T) {
	projs := Projects()
	if len(projs) != 4 {
		t.Fatalf("expected 4 project entries, got %d", len(projs))
	}
	for _, p := range projs {
		if p.GitHubURL == "" {
			t.Errorf("project %s has no GitHubURL", p.Name)
		}
	}
}

func TestEducationAndAchievementsCounts(t *testing.T) {
	if got := len(Education()); got != 2 {
		t.Fatalf("expected 2 education entries, got %d", got)
	}
	if got := len(Achievements()); got != 3 {
		t.Fatalf("expected 3 achievement entries, got %d", got)
	}
}

func TestAboutAndContactLoaded(t *testing.T) {
	if strings.TrimSpace(About()) == "" {
		t.Fatalf("expected About() to be non-empty")
	}
	if strings.TrimSpace(Contact()) == "" {
		t.Fatalf("expected Contact() to be non-empty")
	}
	if len(Socials()) == 0 {
		t.Fatalf("expected at least one social link")
	}
}

func TestMalformedFrontmatterReturnsErrorNotPanic(t *testing.T) {
	bad := "---\nslug: [unterminated\n---\nbody"
	var v Experience
	_, err := frontmatter.Parse(strings.NewReader(bad), &v)
	if err == nil {
		t.Fatalf("expected an error parsing malformed frontmatter, got nil")
	}
}
