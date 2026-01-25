package person

type PersonSlug string

type Person struct {
	Slug PersonSlug `json:"slug"`
	Name string     `json:"name"`
}
