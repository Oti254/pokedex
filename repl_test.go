package main

import (
	"testing"
)

/** 
* TestCleanInput - test suite for cleanInput function
*
*/
func TestCleanInput(t *testing.T) {
	// Creating a slice of the test cases
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: " hello world ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
	}
	
	// Looping over the cases and running tests
	for _, c := range cases {
		actual := cleanInput(c.input)
		
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("expected length: %v, got %v", len(c.expected), len(actual))
		}
		
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("expected: %s, got: %s", expectedWord, word)
			}
		}
	}
}
