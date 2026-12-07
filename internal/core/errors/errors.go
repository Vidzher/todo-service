package core_errors

import "errors"

var ErrNotFound = errors.New("task not found")
var ErrInvalidArgs = errors.New("invalid argument")
