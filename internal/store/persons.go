package store

import (
	"encoding/json"
	"os"
	"split/internal/person"
	"sync"
)

const AllPersonsStoreFile = "store/persons.json"

var allPersonsMu sync.Mutex

// loadAllPersons reads the persons from the JSON file
func loadAllPersons() ([]person.Person, error) {
	file, err := os.Open(AllPersonsStoreFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []person.Person{}, nil // treat as empty list if file doesn't exist
		}
		return nil, err
	}
	defer file.Close()

	var persons []person.Person
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&persons); err != nil && err.Error() != "EOF" {
		return nil, err
	}
	return persons, nil
}

// ListAll returns all Persons.
func ListAllPersons() ([]person.Person, error) {
	allPersonsMu.Lock()
	defer allPersonsMu.Unlock()
	return loadAllPersons()
}
