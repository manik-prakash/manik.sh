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
	viewContact
)

// section describes one entry in the main menu.
type section struct {
	state       viewState
	title       string
	description string
}

// sections is the ordered list of top-level portfolio sections.
var sections = []section{
	{viewAbout, "About", "Bio, focus, and what I'm building"},
	{viewEducation, "Education", "K. J. Somaiya School of Engineering & schooling"},
	{viewExperience, "Experience", "Internships and roles"},
	{viewProjects, "Projects", "Things I've built"},
	{viewAchievements, "Achievements", "Hackathons, programs, recognitions"},
	{viewContact, "Contact", "Email, socials, resume"},
}
