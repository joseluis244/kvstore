package kvstore

import "errors"

var (
	ErrKeyNotFound = errors.New("key not found")
	ErrNotOpen     = errors.New("kvstore not open")
)
