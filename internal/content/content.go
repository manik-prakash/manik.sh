// Package content holds the portfolio's data model and loads it from the
// markdown+frontmatter files embedded in this package.
package content

import "strings"

// Experience is one job/internship/role entry.
type Experience struct {
	Slug     string   `yaml:"slug"`
	RoleName string   `yaml:"title"`
	Org      string   `yaml:"org"`
	Start    string   `yaml:"start"`
	End      string   `yaml:"end"`
	Summary  string   `yaml:"summary"`
	Tags     []string `yaml:"tags"`
	Body     string   `yaml:"-"`
}

func (e Experience) Title() string       { return e.RoleName + " · " + e.Org }
func (e Experience) Description() string { return e.Summary }
func (e Experience) FilterValue() string { return e.Org + " " + e.RoleName }
func (e Experience) Markdown() string    { return e.Body }
func (e Experience) DateRange() string   { return e.Start + " – " + e.End }

// Project is a portfolio project entry.
type Project struct {
	Slug      string   `yaml:"slug"`
	Name      string   `yaml:"name"`
	Tagline   string   `yaml:"tagline"`
	Stack     []string `yaml:"stack"`
	GitHubURL string   `yaml:"github"`
	LiveURL   string   `yaml:"live"`
	Body      string   `yaml:"-"`
}

func (p Project) Title() string       { return p.Name }
func (p Project) Description() string { return p.Tagline }
func (p Project) FilterValue() string { return p.Name }
func (p Project) Markdown() string    { return p.Body }

// EducationEntry is one school/degree entry.
type EducationEntry struct {
	Slug        string `yaml:"slug"`
	Institution string `yaml:"institution"`
	Degree      string `yaml:"degree"`
	Start       string `yaml:"start"`
	End         string `yaml:"end"`
	Body        string `yaml:"-"`
}

// Achievement is one award/hackathon/program entry.
type Achievement struct {
	Slug  string `yaml:"slug"`
	Name  string `yaml:"title"`
	Scope string `yaml:"scope"`
	Date  string `yaml:"date"`
	Body  string `yaml:"-"`
}

func (a Achievement) Title() string       { return a.Name }
func (a Achievement) Description() string { return a.Scope }
func (a Achievement) FilterValue() string { return a.Name }
func (a Achievement) Markdown() string    { return a.Body }

// Social is one contact/social link row. These are hardcoded (not markdown)
// since they're plain key-value pairs with no prose.
type Social struct {
	Label string
	Value string
	URL   string
}

var socials = []Social{
	{Label: "Email", Value: "manikprakash74@gmail.com", URL: "mailto:manikprakash74@gmail.com"},
	{Label: "GitHub", Value: "github.com/manik-prakash", URL: "https://github.com/manik-prakash"},
	{Label: "LinkedIn", Value: "linkedin.com/in/manik-prakash", URL: "https://www.linkedin.com/in/manik-prakash/"},
	{Label: "X / Twitter", Value: "x.com/manikprakash74", URL: "https://x.com/manikprakash74"},
	{Label: "Resume", Value: "Google Drive", URL: "https://drive.google.com/file/d/1kme59R4cig7EPyTtn6dYYLW1yi8V170V/view"},
}

// Socials returns the contact/social rows.
func Socials() []Social { return socials }

// EducationMarkdown renders all education entries as a single markdown
// document, since Education is shown as one static page, not a drilldown.
func EducationMarkdown() string {
	var b strings.Builder
	for i, e := range Education() {
		if i > 0 {
			b.WriteString("\n\n---\n\n")
		}
		b.WriteString("## " + e.Institution + "\n\n")
		b.WriteString("*" + e.Degree + " — " + e.Start + " to " + e.End + "*\n\n")
		b.WriteString(e.Body)
	}
	return b.String()
}

// ContactMarkdown renders the contact prose plus the social/contact rows as
// a single markdown document.
func ContactMarkdown() string {
	var b strings.Builder
	b.WriteString(Contact())
	b.WriteString("\n\n")
	for _, s := range Socials() {
		b.WriteString("- **" + s.Label + "**: [" + s.Value + "](" + s.URL + ")\n")
	}
	return b.String()
}
