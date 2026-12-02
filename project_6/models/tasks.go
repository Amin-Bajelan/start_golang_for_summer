package models

import (
	"fmt"
	"sync"
	"time"

	"project_6/apperrors"
)

type Task struct {
	ID         int
	Name       string
	DurationMs int
	ShouldFail bool
}

type Runner interface {
	Execute(task Task) error
}

type HTTPRunner struct {
	Endpoint string
}

func (h HTTPRunner) Execute(task Task) error {
	if task.Name == "" || task.DurationMs <= 0 {
		return fmt.Errorf("http runner (%s) invalid task %d: %w", h.Endpoint, task.ID, apperrors.ErrInvalidTask)
	}

	time.Sleep(time.Duration(task.DurationMs) * time.Millisecond)

	if task.ShouldFail {
		return fmt.Errorf("http runner (%s) failed task %d: %w", h.Endpoint, task.ID, apperrors.ErrTaskTimeout)
	}

	fmt.Printf("[HTTP -> %s] Task %d (%s) completed\n", h.Endpoint, task.ID, task.Name)
	return nil
}

type DBRunner struct {
	Table string
}

func (d DBRunner) Execute(task Task) error {
	if task.Name == "" || task.DurationMs <= 0 {
		return fmt.Errorf("db runner (%s) invalid task %d: %w", d.Table, task.ID, apperrors.ErrInvalidTask)
	}

	time.Sleep(time.Duration(task.DurationMs) * time.Millisecond)

	if task.ShouldFail {
		return fmt.Errorf("db runner (%s) failed task %d: %w", d.Table, task.ID, apperrors.ErrTaskTimeout)
	}

	fmt.Printf("[DB -> %s] Task %d (%s) completed\n", d.Table, task.ID, task.Name)
	return nil
}

type Stats struct {
	mu        sync.Mutex
	Completed int
	Failed    int
}

func (s *Stats) RecordSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Completed++
}

func (s *Stats) RecordFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Failed++
}