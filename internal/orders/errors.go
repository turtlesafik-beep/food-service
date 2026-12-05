package orders

import "errors"

var ErrOrderNotFound = errors.New("order not found")

var ErrIngredientNotFound = errors.New("order ingredient not found")

// ErrInvalidPhone is returned when a submitted phone number is incomplete or
// does not match the numbering plan of its country.
var ErrInvalidPhone = errors.New("customer phone is invalid")

// ErrTemporarilyUnavailable means the database stayed locked after the retry
// budget. The API returns 503 with Retry-After instead of losing the order as
// a validation error.
var ErrTemporarilyUnavailable = errors.New("order service is temporarily busy")

// Validation errors for the public order limits.
var (
	ErrCustomerNameTooLong = errors.New("customer name is too long")
	ErrCommentTooLong      = errors.New("comment is too long")
	ErrTooManyOrderItems   = errors.New("order contains too many items")
	ErrItemQuantityTooHigh = errors.New("quantity exceeds maximum")
	ErrTooManyCustomDishes = errors.New("order contains too many custom dishes")
)
