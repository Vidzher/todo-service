package core_errors

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalidArgs = errors.New("invalid argument")
var ErrForbidden = errors.New("forbidden")
var ErrTimeout = errors.New("timeout")
