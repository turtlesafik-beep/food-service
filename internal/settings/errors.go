package settings

import "errors"

var (
	ErrInvalidCurrency = errors.New("invalid currency")
	ErrLogoNotUploaded = errors.New("site logo is not uploaded")
)
