package util

import "testing"

func TestCredentials(t *testing.T) {
	for _, test := range []struct {
		email, password, name string
		valid                 bool
	}{
		{"alice@example.test", "correct-password", "Alice", true},
		{"not-an-email", "correct-password", "Alice", false},
		{"Alice <alice@example.test>", "correct-password", "Alice", false},
		{"alice@example.test", "short", "Alice", false},
		{"alice@example.test", "correct-password", "", false},
	} {
		_, err := ValidateCredentials(test.email, test.password, test.name)
		if (err == nil) != test.valid {
			t.Errorf("credentials %q: %v", test.email, err)
		}
	}
}
