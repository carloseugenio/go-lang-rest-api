package repository

import (
	"fmt"
	"reflect"
)

// RequestError represents a custom API validation/client error
type RequestError struct {
	StatusCode int
	Message    string
	Err        error
}

// Error implements the built-in error interface
func (r *RequestError) Error() string {
	if r.Err != nil {
		return fmt.Sprintf("status %d: %s: %v", r.StatusCode, r.Message, r.Err)
	}
	return fmt.Sprintf("status %d: %s", r.StatusCode, r.Message)
}

// Unwrap allows standard library errors functions to traverse wrapped errors
func (r *RequestError) Unwrap() error {
	return r.Err
}

type BusinessError struct {
	Message string
}

const RECORD_NOT_FOUND_MSG_TEMPLATE = "Record not found for ID [%v] with type [%v]"
type DBError struct {
	Message string
}

type RecordNotFoundError struct {
	message string
	// the entity name that was not found
	entity any
	// the entity ID that was not found
	ID string
}

// Record not found error implementation of standard error interface
func (rnf *RecordNotFoundError) Error() string {
	return fmt.Sprintf(RECORD_NOT_FOUND_MSG_TEMPLATE, 
		rnf.ID, reflect.TypeOf(rnf.entity).Name())
}
