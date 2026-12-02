package main

import (
	"errors"
	"fmt"
	"sync"

	"project_8/models"
	"project_8/walleterror"
)

func processTransaction(
	workerID int,
	ch <-chan models.Transaction,
	proc models.Processor,
	wallet *models.Wallet,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for tx := range ch {
		newBal, err := wallet.ApplyTransaction(tx, proc)
		if err != nil {
			fmt.Printf("[Worker-%d] Tx #%d failed: %v\n", workerID, tx.ID, err)
			if errors.Is(err, walleterror.ErrInvalidAmount) {
				fmt.Printf("[Worker-%d] -> Reason: invalid amount\n", workerID)
			} else if errors.Is(err, walleterror.ErrInsufficientFunds) {
				fmt.Printf("[Worker-%d] -> Reason: insufficient funds\n", workerID)
			}
			continue
		}

		fmt.Printf("[Worker-%d] Tx #%d (%s %.0f) succeeded -> Balance: %d\n",
			workerID, tx.ID, tx.Kind, tx.Amount, newBal)
	}
}

func main() {
	txs := []models.Transaction{
		{ID: 1, Kind: "deposit", Amount: 100},
		{ID: 2, Kind: "withdraw", Amount: 50},
		{ID: 3, Kind: "withdraw", Amount: 60},
		{ID: 4, Kind: "deposit", Amount: -10},
	}

	ch := make(chan models.Transaction, len(txs))
	for _, tx := range txs {
		ch <- tx
	}
	close(ch)

	var wg sync.WaitGroup
	wallet := &models.Wallet{}
	var proc models.Processor = models.StandardProcessor{}

	workerCount := 2
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go processTransaction(i, ch, proc, wallet, &wg)
	}

	wg.Wait()

	fmt.Println("=== Final Wallet Summary ===")
	fmt.Printf("Balance: %d | Success: %d | Failed: %d\n",
		wallet.GetBalance(), wallet.SuccessCount, wallet.FailureCount)
}