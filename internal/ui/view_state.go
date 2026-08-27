package ui

// viewState identifies which screen is currently active.
type viewState int

const (
	viewMenu viewState = iota
	viewAbout
	viewEducation
	viewExperience
	viewProjects
	viewAchievements
	viewActivity
	viewContact
)

// section describes one entry in the main menu. slug is used both for the
// shell-prompt-style breadcrumb path and for the command palette's `cd`
// command.
type section struct {
	state       viewState
	slug        string
	title       string
	description string
}

// sections is the ordered list of top-level portfolio sections.
var sections = []section{
	{viewAbout, "about", "About", "Bio, focus, and what I'm building"},
	{viewEducation, "education", "Education", "K. J. Somaiya School of Engineering & schooling"},
	{viewExperience, "experience", "Experience", "Internships and roles"},
	{viewProjects, "projects", "Projects", "Things I've built"},
	{viewAchievements, "achievements", "Achievements", "Hackathons, programs, recognitions"},
	{viewActivity, "activity", "Activity", "GitHub contributions"},
	{viewContact, "contact", "Contact", "Email, socials, resume"},
}
