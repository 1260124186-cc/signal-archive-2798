package domain

import "errors"

var (
	ErrNotFound     = errors.New("record not found")
	ErrDuplicate    = errors.New("record already exists")
	ErrInvalidState = errors.New("record state does not allow this action")
	ErrEmptyResult  = errors.New("no records matched")
	ErrInvalidInput = errors.New("invalid input")
)
