package person

import "strings"

type PersonSlug string

type Person struct {
	Slug PersonSlug `json:"slug"`
	Name string     `json:"name"`
}

// New builds a Person from a display name, deriving a canonical slug from it.
// It reports ok=false if the name is empty (or only whitespace).
func New(name string) (Person, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Person{}, false
	}
	slug := PersonSlug(strings.ToLower(strings.Join(strings.Fields(name), "-")))
	return Person{Slug: slug, Name: name}, true
}
