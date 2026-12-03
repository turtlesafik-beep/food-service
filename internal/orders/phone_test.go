package orders

import (
	"errors"
	"strings"
	"testing"
)

func TestIsPhoneSearch(t *testing.T) {
	tests := []struct {
		query string
		want  bool
	}{
		{query: "+54 9 11 1234-5678", want: true},
		{query: "(034) 612-345-678", want: true},
		{query: "5491112345678", want: true},
		{query: "Иван 2", want: false},
		{query: "Marco", want: false},
	}

	for _, test := range tests {
		if got := isPhoneSearch(test.query); got != test.want {
			t.Errorf("isPhoneSearch(%q) = %v, want %v", test.query, got, test.want)
		}
	}
}

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "argentina international mobile",
			input: "+54 9 11 1234-5678",
			want:  "+5491112345678",
		},
		{
			name:  "argentina national trunk format",
			input: "011 15 1234-5678",
			want:  "+5491112345678",
		},
		{
			name:  "spain",
			input: "+34 612 345 678",
			want:  "+34612345678",
		},
		{
			name:  "russia",
			input: "+7 999 123-45-67",
			want:  "+79991234567",
		},
		{
			name:  "international access prefix",
			input: "0034612345678",
			want:  "+34612345678",
		},
		{
			name:    "incomplete argentina mobile",
			input:   "+54 9 11 1234",
			wantErr: true,
		},
		{
			name:    "letters",
			input:   "not-a-phone",
			wantErr: true,
		},
		{
			name:    "empty",
			input:   "   ",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := normalizePhone(test.input)

			if test.wantErr {
				if !errors.Is(err, ErrInvalidPhone) {
					t.Fatalf("normalizePhone(%q) error = %v, want ErrInvalidPhone", test.input, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("normalizePhone(%q) error = %v", test.input, err)
			}
			if got != test.want {
				t.Fatalf("normalizePhone(%q) = %q, want %q", test.input, got, test.want)
			}
			if !strings.HasPrefix(got, "+") {
				t.Fatalf("normalizePhone(%q) = %q, lost the leading plus", test.input, got)
			}
		})
	}
}
