package store

import (
	"context"
	"split/internal/transaction"
)

// ListAllTransactions returns all transactions, newest first.
func ListAllTransactions(ctx context.Context) ([]transaction.Transaction, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT uuid, created_at, name, amount, split, payer
		FROM transactions
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := []transaction.Transaction{}
	for rows.Next() {
		var t transaction.Transaction
		if err := rows.Scan(&t.UUID, &t.CreatedAt, &t.Name, &t.Amount, &t.Split, &t.Payer); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, rows.Err()
}

// CreateTransaction inserts a new transaction.
func CreateTransaction(ctx context.Context, newTransaction transaction.Transaction) (*transaction.Transaction, error) {
	_, err := db.ExecContext(ctx, `
		INSERT INTO transactions (uuid, created_at, name, amount, split, payer)
		VALUES (?, ?, ?, ?, ?, ?)`,
		newTransaction.UUID,
		newTransaction.CreatedAt,
		newTransaction.Name,
		newTransaction.Amount,
		newTransaction.Split,
		newTransaction.Payer,
	)
	if err != nil {
		return nil, err
	}
	return &newTransaction, nil
}

// DeleteTransaction removes the transaction with the given UUID.
func DeleteTransaction(ctx context.Context, uuid transaction.TransactionUUID) error {
	_, err := db.ExecContext(ctx, `DELETE FROM transactions WHERE uuid = ?`, uuid)
	return err
}
