package main

import (
	"errors"
	"fmt"
	"sync"

	"project_7/models"
	"project_7/order_error"
)

func processOrders(
	workerID int,
	ordersCh <-chan models.Order,
	pricer models.Pricer,
	status *models.OrderStatus,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for order := range ordersCh {
		total, err := pricer.CalculateTotal(order)
		if err != nil {
			fmt.Printf("[Worker-%d] Order #%d rejected: %v\n", workerID, order.ID, err)
			if errors.Is(err, order_error.ErrEmptyItems) {
				fmt.Printf("[Worker-%d] -> Cause: empty items\n", workerID)
			} else if errors.Is(err, order_error.ErrNegativePrice) {
				fmt.Printf("[Worker-%d] -> Cause: negative price\n", workerID)
			}
			status.UpdateRejectedCount()
			continue
		}

		fmt.Printf("[Worker-%d] Order #%d (Table %d) approved -> Total: %d\n", workerID, order.ID, order.Table, total)
		status.UpdateTotalRevenue(float64(total))
	}
}

func main() {
	orders := []models.Order{
		{ID: 1, Table: 2, Items: []string{"Latte", "Croissant"}, Price: 250},
		{ID: 2, Table: 5, Items: []string{}, Price: 120},
		{ID: 3, Table: 1, Items: []string{"Espresso"}, Price: -50},
		{ID: 4, Table: 8, Items: []string{"Burger", "Fries", "Soda"}, Price: 480},
		{ID: 5, Table: 3, Items: []string{"Tea"}, Price: 90},
	}

	ordersCh := make(chan models.Order, len(orders))
	for _, ord := range orders {
		ordersCh <- ord
	}
	close(ordersCh)

	var wg sync.WaitGroup
	status := &models.OrderStatus{}


	pricer := models.StandardPricer{}

	workerCount := 2
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go processOrders(i, ordersCh, pricer, status, &wg)
	}

	wg.Wait()

	fmt.Println("=== Final Billing Summary ===")
	fmt.Printf("Total Revenue: %.2f | Rejected Orders: %d\n", status.TotalRevenue, status.RejectedCount)
}