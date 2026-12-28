package domain

import "errors"

var (
    ErrCodeAlreadyExists = errors.New("short code already exists")
    ErrURLNotFound       = errors.New("short code not found")
    ErrInvalidURL        = errors.New("invalid URL")
)