package models

import (
	"fmt"
	"project_8/walleterror"
	"sync"
)

type Processor interface {
	Process(tx Transaction, currentBalance int) (newBalance int, err error)
}

type Transaction struct {
	ID     int     `json:"id"`
	Kind   string  `json:"kind"`
	Amount float64 `json:"amount"`
}

type StandardProcessor struct{}

func (sp StandardProcessor) Process(tx Transaction, currentBalance int) (int, error) {
	if tx.Amount <= 0 {
		return currentBalance, fmt.Errorf("transaction id: %d error: %w", tx.ID, walleterror.ErrInvalidAmount)
	}

	switch tx.Kind {
	case "deposit":
		return currentBalance + int(tx.Amount), nil
	case "withdraw":
		if tx.Amount > float64(currentBalance) {
			return currentBalance, fmt.Errorf("transaction id: %d error: %w", tx.ID, walleterror.ErrInsufficientFunds)
		}
		return currentBalance - int(tx.Amount), nil
	default:
		return currentBalance, fmt.Errorf("transaction id: %d unknown kind: %s", tx.ID, tx.Kind)
	}
}

type BonusProcessor struct {
	BonusAmount int `json:"bonus_amount"`
}

func (bp BonusProcessor) Process(tx Transaction, currentBalance int) (int, error) {
	if tx.Amount <= 0 {
		return currentBalance, fmt.Errorf("transaction id: %d error: %w", tx.ID, walleterror.ErrInvalidAmount)
	}

	switch tx.Kind {
	case "deposit":
		return currentBalance + int(tx.Amount) + bp.BonusAmount, nil
	case "withdraw":
		if tx.Amount > float64(currentBalance) {
			return currentBalance, fmt.Errorf("transaction id: %d error: %w", tx.ID, walleterror.ErrInsufficientFunds)
		}
		return currentBalance - int(tx.Amount), nil
	default:
		return currentBalance, fmt.Errorf("transaction id: %d unknown kind: %s", tx.ID, tx.Kind)
	}
}

type Wallet struct {
	mu           sync.Mutex
	Balance      int `json:"balance"`
	SuccessCount int `json:"success_count"`
	FailureCount int `json:"failure_count"`
}

func (w *Wallet) RecordSuccess(newBalance int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Balance = newBalance
	w.SuccessCount++
}

func (w *Wallet) RecordFailure() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.FailureCount++
}

func (w *Wallet) GetBalance() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Balance
}


func (w *Wallet) ApplyTransaction(tx Transaction, proc Processor) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	newBalance, err := proc.Process(tx, w.Balance)
	if err != nil {
		w.FailureCount++
		return w.Balance, err
	}

	w.Balance = newBalance
	w.SuccessCount++
	return w.Balance, nil
}
