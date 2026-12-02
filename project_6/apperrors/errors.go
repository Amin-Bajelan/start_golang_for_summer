package apperrors

import "errors"

var (
	ErrTaskTimeout = errors.New("task execution timed out")
	ErrInvalidTask = errors.New("invalid task configuration")
)