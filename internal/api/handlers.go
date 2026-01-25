package api

import (
	"encoding/json"
	"net/http"
	"split/internal/store"
	"split/internal/transaction"
)

// ListAllTransactions handles GET /transactions
func ListAllTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := store.ListAll()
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
		Name   string             `json:"name"`
		Amount float32            `json:"amount"`
		Split  int                `json:"split"`
		Payer  transaction.Person `json:"payer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	newTransaction := transaction.NewTransaction(req.Name, req.Amount, req.Split, req.Payer)
	_, err := store.Create(*newTransaction)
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
	err := store.Delete(transaction.TransactionUUID(uuidString))
	if err != nil {
		http.Error(w, "Failed to delete transaction", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
