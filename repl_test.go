package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   hello    world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " guard your warren ",
			expected: []string{"guard", "your", "warren"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "the brain when drained",
			expected: []string{"the", "brain", "when", "drained"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Expected %d items in slice, but got %d instead", len(actual), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected %s, but got %s instead", expectedWord, word)
			}
		}
	}
}
