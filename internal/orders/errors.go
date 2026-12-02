package orders

import "errors"

var ErrOrderNotFound = errors.New("order not found")

// ErrInvalidPhone is returned when a submitted phone number is incomplete or
// does not match the numbering plan of its country.
var ErrInvalidPhone = errors.New("customer phone is invalid")
