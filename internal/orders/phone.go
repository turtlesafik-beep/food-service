package orders

import (
	"strings"

	"github.com/nyaruka/phonenumbers"
)

// defaultPhoneRegion is used when a request contains only a national number.
// The public checkout always sends the full international value, but this
// keeps older clients that still submit a local number usable.
const defaultPhoneRegion = "AR"

// normalizePhone validates a phone number against the international numbering
// plan and returns it in E.164 form. The leading "+" is always preserved.
// Validation uses libphonenumber metadata, never a hand-written regexp for all
// countries.
func normalizePhone(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrInvalidPhone
	}

	region := defaultPhoneRegion
	if strings.HasPrefix(value, "+") {
		region = "ZZ"
	} else if strings.HasPrefix(value, "00") {
		// Accept the international access prefix used in many countries.
		value = "+" + strings.TrimSpace(value[2:])
		region = "ZZ"
	}

	number, err := phonenumbers.Parse(value, region)
	if err != nil || !phonenumbers.IsValidNumber(number) {
		return "", ErrInvalidPhone
	}

	return phonenumbers.Format(number, phonenumbers.E164), nil
}

// isPhoneSearch reports whether a query contains only phone characters. It
// prevents a name such as "Client 2" from also matching unrelated phone rows.
func isPhoneSearch(value string) bool {
	for _, char := range value {
		switch {
		case char >= '0' && char <= '9':
		case char == ' ', char == '+', char == '-', char == '(', char == ')',
			char == '.', char == '/', char == '\t':
		default:
			return false
		}
	}

	return true
}

// phoneDigits returns only the digits of a value. It is used to compare a
// search query with phone numbers stored in any historical format.
func phoneDigits(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))

	for _, char := range value {
		if char >= '0' && char <= '9' {
			builder.WriteRune(char)
		}
	}

	return builder.String()
}
