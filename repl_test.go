package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   Torchic TREECKO Mudkip",
			expected: []string{"torchic", "treecko", "mudkip"},
		},
		{
			input:    "ENTEI RAIKOU 	SUICUNE",
			expected: []string{"entei", "raikou", "suicune"},
		},
	}

	for _, c := range cases {
		output := cleanInput(c.input)
		if len(output) != len(c.expected) {
			t.Fatalf("Output slice length does not match the expected value:\n %v vs. %v", output, c.expected)
		}
		for i, _ := range output {
			if output[i] != c.expected[i] {
				t.Fatalf("Word at index %d does not match %s", i, c.expected[i])
			}
		}
	}
}
