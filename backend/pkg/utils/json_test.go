package utils

import "testing"

func TestStripJSONFence(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"```json\n{\"a\":1}\n```", "{\"a\":1}"},
		{"```\n{\"a\":1}\n```", "{\"a\":1}"},
		{"  ```json {\"a\":1} ```  ", "{\"a\":1}"},
		{"{\"a\":1}", "{\"a\":1}"},
		{"  {\"a\":1}  ", "{\"a\":1}"},
	}

	for _, c := range cases {
		got := StripJSONFence(c.input)
		if got != c.expected {
			t.Errorf("StripJSONFence(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}
