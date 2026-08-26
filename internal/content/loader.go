package content

import (
	"fmt"
	"path"
	"strings"

	"github.com/adrg/frontmatter"
)

var (
	experiences  []Experience
	projects     []Project
	education    []EducationEntry
	achievements []Achievement
	aboutMD      string
	contactMD    string
)

func init() {
	var err error
	if experiences, err = loadEntries("experience", func(e *Experience, body string) { e.Body = body }); err != nil {
		panic(fmt.Errorf("content: load experience: %w", err))
	}
	if projects, err = loadEntries("projects", func(p *Project, body string) { p.Body = body }); err != nil {
		panic(fmt.Errorf("content: load projects: %w", err))
	}
	if education, err = loadEntries("education", func(e *EducationEntry, body string) { e.Body = body }); err != nil {
		panic(fmt.Errorf("content: load education: %w", err))
	}
	if achievements, err = loadEntries("achievements", func(a *Achievement, body string) { a.Body = body }); err != nil {
		panic(fmt.Errorf("content: load achievements: %w", err))
	}
	if aboutMD, err = loadDoc("about.md"); err != nil {
		panic(fmt.Errorf("content: load about: %w", err))
	}
	if contactMD, err = loadDoc("contact.md"); err != nil {
		panic(fmt.Errorf("content: load contact: %w", err))
	}
}

// loadEntries reads every .md file in content/<dir> (sorted by filename, so
// "01-foo.md" sorts before "02-bar.md"), parses its YAML frontmatter into a T,
// and sets the parsed markdown body via setBody.
func loadEntries[T any](dir string, setBody func(*T, string)) ([]T, error) {
	dirPath := path.Join("content", dir)
	dirEntries, err := contentFS.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", dirPath, err)
	}

	var out []T
	for _, de := range dirEntries {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".md") {
			continue
		}
		raw, err := contentFS.ReadFile(path.Join(dirPath, de.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", de.Name(), err)
		}

		var item T
		rest, err := frontmatter.Parse(strings.NewReader(string(raw)), &item)
		if err != nil {
			return nil, fmt.Errorf("parse frontmatter in %s: %w", de.Name(), err)
		}
		setBody(&item, strings.TrimSpace(string(rest)))
		out = append(out, item)
	}
	return out, nil
}

// loadDoc reads a single markdown file (no frontmatter) from content/.
func loadDoc(name string) (string, error) {
	raw, err := contentFS.ReadFile(path.Join("content", name))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return string(raw), nil
}

// Experiences returns all experience entries, in filename order.
func Experiences() []Experience { return experiences }

// Projects returns all project entries, in filename order.
func Projects() []Project { return projects }

// Education returns all education entries, in filename order.
func Education() []EducationEntry { return education }

// Achievements returns all achievement entries, in filename order.
func Achievements() []Achievement { return achievements }

// About returns the raw markdown for the About/bio page.
func About() string { return aboutMD }

// Contact returns the raw markdown for the Contact page (prose, not the
// structured Socials rows).
func Contact() string { return contactMD }
