package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"split/internal/person"
	"split/internal/store"
	"split/internal/transaction"
)

// ListAllPersons handles GET /persons
func ListAllPersons(w http.ResponseWriter, r *http.Request) {
	persons, err := store.ListAllPersons(r.Context())
	if err != nil {
		http.Error(w, "Failed to load persons", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(persons)
}

// CreatePerson handles POST /persons/create. The slug is derived server-side from the
// name so it stays canonical regardless of which client posts.
func CreatePerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	newPerson, ok := person.New(req.Name)
	if !ok {
		http.Error(w, "Missing name", http.StatusBadRequest)
		return
	}

	if _, err := store.CreatePerson(r.Context(), newPerson); err != nil {
		http.Error(w, "Failed to create person", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// DeletePerson handles PUT /persons/{slug}/delete
func DeletePerson(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		http.Error(w, "Missing person slug", http.StatusBadRequest)
		return
	}
	err := store.DeletePerson(r.Context(), person.PersonSlug(slug))
	if errors.Is(err, store.ErrPersonInUse) {
		http.Error(w, "Person has transactions and cannot be removed", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Failed to delete person", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListAllTransactions handles GET /transactions
func ListAllTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := store.ListAllTransactions(r.Context())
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
	_, err := store.CreateTransaction(r.Context(), *newTransaction)
	if err != nil {
		http.Error(w, "Failed to create transaction", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// DeleteTransaction handles PUT /transactions/{uuid}/delete
func DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	uuidString := r.PathValue("uuid")
	if uuidString == "" {
		http.Error(w, "Missing transaction UUID", http.StatusBadRequest)
		return
	}
	err := store.DeleteTransaction(r.Context(), transaction.TransactionUUID(uuidString))
	if err != nil {
		http.Error(w, "Failed to delete transaction", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
