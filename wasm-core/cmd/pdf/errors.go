package main

import "errors"

var (
	ErrNoFile     = errors.New("NO_FILE")
	ErrEmptyInput = errors.New("EMPTY_INPUT")
)
