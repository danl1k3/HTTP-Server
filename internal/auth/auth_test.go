package auth

import "testing"

func TestHashing(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:   "Test simple password",
			input:  "pa$$w0rd",
			expected: true,
		},
		{
			name:   "Test complex password",
			input:  "You!Dont@Gue$$it343_#3",
			expected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hash, err := HashPassword(tc.input)
			if err != nil {
				t.Error(err)
			}
			actual, err := CheckPasswordHash(tc.input, hash)
			if err != nil {
				t.Error(err)
			}
			if actual != tc.expected {
				t.Errorf("Passwords didnt match! want %v got %v", tc.expected, actual)
			}
		})
	}
}
