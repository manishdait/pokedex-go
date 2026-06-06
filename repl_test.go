package main

import "testing"

func TestCleanText(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello World",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanText(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf(
				"actual len `%d` not match expected len `%d`",
				len(actual),
				len(c.expected),
			)
			continue
		}

		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf(
					"actual `%s` not match expected `%s`",
					actual[i],
					c.expected[i],
				)
			}
		}
	}
}
