package api

import (
	"encoding/json"
	"net/http"
	"split/internal/person"
	"split/internal/store"
	"split/internal/transaction"
)

// ListAllPersons handles GET /persons
func ListAllPersons(w http.ResponseWriter, r *http.Request) {
	persons, err := store.ListAllPersons()
	if err != nil {
		http.Error(w, "Failed to load persons", http.StatusInternalServerError)
		return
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
