package transaction

import (
	"split/internal/person"
	"time"

	"github.com/google/uuid"
)

type TransactionUUID string

// Transaction represents an expense to be split
type Transaction struct {
	UUID      TransactionUUID   `json:"uuid"`
	CreatedAt time.Time         `json:"created_at"`
	Name      string            `json:"name"`
	Amount    float32           `json:"amount"`
	Split     int               `json:"split"` // Percentage that the Payer Pays
	Payer     person.PersonSlug `json:"payer"`
}

// NewTransaction creates a new Transaction with a unique ID and timestamp.
func NewTransaction(name string, amount float32, split int, payer person.PersonSlug) *Transaction {
	return &Transaction{
		UUID:      TransactionUUID(uuid.NewString()),
		CreatedAt: time.Now(),
		Name:      name,
		Amount:    amount,
		Split:     split,
		Payer:     payer,
	}
}
