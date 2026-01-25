package store

import (
	"encoding/json"
	"os"
	"split/internal/transaction"
	"sync"
)

const AllGroceryStoreFile = "store/transactions.json"

var allTransactionsMu sync.Mutex

// loadAllTransactions reads the transactions from the JSON file
func loadAllTransactions() ([]transaction.Transaction, error) {
	file, err := os.Open(AllGroceryStoreFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []transaction.Transaction{}, nil // treat as empty list if file doesn't exist
		}
		return nil, err
	}
	defer file.Close()

	var transactions []transaction.Transaction
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&transactions); err != nil && err.Error() != "EOF" {
		return nil, err
	}
	return transactions, nil
}

// saveAllTransactions writes the transactions to the JSON file
func saveAllTransactions(transactions []transaction.Transaction) error {
	if err := os.MkdirAll("store", os.ModePerm); err != nil {
		return err
	}

	file, err := os.Create(AllGroceryStoreFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(transactions)
}

// ListAll returns all transactions.
func ListAllTransactions() ([]transaction.Transaction, error) {
	allTransactionsMu.Lock()
	defer allTransactionsMu.Unlock()
	return loadAllTransactions()
}

// Create adds a new transaction with the given name.
func CreateTransaction(newTransaction transaction.Transaction) (*transaction.Transaction, error) {
	allTransactionsMu.Lock()
	defer allTransactionsMu.Unlock()

	transactions, err := loadAllTransactions()
	if err != nil {
		return nil, err
	}

	transactions = append(transactions, newTransaction)

	if err := saveAllTransactions(transactions); err != nil {
		return nil, err
	}
	return &newTransaction, nil
}

// Delete removes a transaction with the given ID.
func DeleteTransaction(uuid transaction.TransactionUUID) error {
	allTransactionsMu.Lock()
	defer allTransactionsMu.Unlock()

	transactions, err := loadAllTransactions()
	if err != nil {
		return err
	}

	for i, t := range transactions {
		if t.UUID == uuid {
			transactions = append(transactions[:i], transactions[i+1:]...)
			break
		}
	}

	if err := saveAllTransactions(transactions); err != nil {
		return err
	}
	return nil
}
