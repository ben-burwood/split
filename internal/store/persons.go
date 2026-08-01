package store

import (
	"context"
	"errors"
	"split/internal/person"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrPersonInUse is returned by DeletePerson when the person is still referenced
// by a transaction, so callers can surface a conflict rather than a generic error.
var ErrPersonInUse = errors.New("person is referenced by a transaction")

// ListAllPersons returns all persons, ordered by name.
func ListAllPersons(ctx context.Context) ([]person.Person, error) {
	rows, err := db.QueryContext(ctx, `SELECT slug, name FROM persons ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	persons := []person.Person{}
	for rows.Next() {
		var p person.Person
		if err := rows.Scan(&p.Slug, &p.Name); err != nil {
			return nil, err
		}
		persons = append(persons, p)
	}
	return persons, rows.Err()
}

// CreatePerson inserts a new person, updating the name if the slug already exists.
func CreatePerson(ctx context.Context, newPerson person.Person) (*person.Person, error) {
	_, err := db.ExecContext(ctx, `
		INSERT INTO persons (slug, name)
		VALUES (?, ?)
		ON CONFLICT(slug) DO UPDATE SET name = excluded.name`,
		newPerson.Slug, newPerson.Name)
	if err != nil {
		return nil, err
	}
	return &newPerson, nil
}

// DeletePerson removes the person with the given slug. If the person is still
// referenced by a transaction, the foreign key constraint fails and ErrPersonInUse
// is returned.
func DeletePerson(ctx context.Context, slug person.PersonSlug) error {
	_, err := db.ExecContext(ctx, `DELETE FROM persons WHERE slug = ?`, slug)
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
		return ErrPersonInUse
	}
	return err
}
