package api

import (
	"encoding/json"
	"net/http"
	"os"
	"split/internal/person"
	"split/internal/store"
	"split/internal/transaction"
	"strings"
)

// ListAllPersons handles GET /persons
func ListAllPersons(w http.ResponseWriter, r *http.Request) {
	rawPersons := os.Getenv("SPLIT_PERSONS")
	if rawPersons == "" {
		http.Error(w, "Failed to load Persons from Environment", http.StatusInternalServerError)
		return
	}

	personEntries := strings.Split(rawPersons, ",")
	var persons []person.Person
	for _, entry := range personEntries {
		parts := strings.SplitN(entry, ":", 2)
		if len(parts) != 2 {
			continue // skip malformed entries
		}
		persons = append(persons, person.Person{
			Slug: person.PersonSlug(parts[0]),
			Name: parts[1],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(persons)
}

// ListAllTransactions handles GET /transactions
func ListAllTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := store.ListAllTransactions()
	if err != nil {
		http.Error(w, "Failed to load transactions", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

// CreateTransaction handles POST /transactions/create
func CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string            `json:"name"`
		Amount    float32           `json:"amount"`
		Split     int               `json:"split"`
		PayerSlug person.PersonSlug `json:"payer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	newTransaction := transaction.NewTransaction(req.Name, req.Amount, req.Split, req.PayerSlug)
	_, err := store.CreateTransaction(*newTransaction)
	if err != nil {
		http.Error(w, "Failed to create transaction", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

// DeleteTransaction handles DELETE /transactions/{uuid}
func DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	uuidString := r.PathValue("uuid")
	if uuidString == "" {
		http.Error(w, "Missing transaction UUID", http.StatusBadRequest)
		return
	}
	err := store.DeleteTransaction(transaction.TransactionUUID(uuidString))
	if err != nil {
		http.Error(w, "Failed to delete transaction", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
