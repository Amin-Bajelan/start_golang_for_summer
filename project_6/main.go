package main

import (
	"errors"
	"fmt"
	"sync"

	"project_6/apperrors"
	"project_6/models"
)

func worker(id int, tasksCh <-chan models.Task, runner models.Runner, stats *models.Stats, wg *sync.WaitGroup) {
	defer wg.Done()

	for task := range tasksCh {
		func(t models.Task) {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("[Worker-%d] Recovered from panic on task %d: %v\n", id, t.ID, r)
					stats.RecordFailure()
				}
			}()

			err := runner.Execute(t)
			if err != nil {
				fmt.Printf("[Worker-%d] Task %d failed: %v\n", id, t.ID, err)
				if errors.Is(err, apperrors.ErrInvalidTask) {
					fmt.Printf("[Worker-%d] -> Cause: invalid task configuration\n", id)
				} else if errors.Is(err, apperrors.ErrTaskTimeout) {
					fmt.Printf("[Worker-%d] -> Cause: execution timeout\n", id)
				}
				stats.RecordFailure()
				return
			}

			stats.RecordSuccess()
		}(task)
	}
}

func main() {
	tasks := []models.Task{
		{ID: 1, Name: "fetch-user-profile", DurationMs: 120, ShouldFail: false},
		{ID: 2, Name: "charge-card", DurationMs: 150, ShouldFail: true},
		{ID: 3, Name: "", DurationMs: 100, ShouldFail: false},
		{ID: 4, Name: "send-invoice", DurationMs: 90, ShouldFail: false},
		{ID: 5, Name: "sync-inventory", DurationMs: 140, ShouldFail: true},
		{ID: 6, Name: "write-audit-log", DurationMs: 80, ShouldFail: false},
	}

	tasksCh := make(chan models.Task, len(tasks))
	for _, t := range tasks {
		tasksCh <- t
	}
	close(tasksCh)

	var wg sync.WaitGroup
	stats := &models.Stats{}
	runner := models.HTTPRunner{Endpoint: "https://api.example.com/v1"}

	workerCount := 3
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, tasksCh, runner, stats, &wg)
	}

	wg.Wait()

	fmt.Println("=== Final Stats ===")
	fmt.Printf("Completed: %d | Failed: %d\n", stats.Completed, stats.Failed)
}