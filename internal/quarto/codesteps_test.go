package quarto

import "testing"

func TestCodeSteps(t *testing.T) {
	for body, bad := range map[string]bool{
		"```{.go code-line-numbers=\"1-3|5|7-9\"}\n":   false,
		"```{.go code-line-numbers=\"|2, 4-6\"}\n":     false,
		"```{.go code-line-numbers=\"true\"}\n":        false,
		"```go\nx := `code-line-numbers=\"x\"`\n```\n": false,
		"```{.go code-line-numbers=\"1-3|x\"}\n":       true,
		"~~~{.py code-line-numbers=\"1-3|5-\"}\n":      true,
	} {
		if err := codeSteps([]byte(body)); (err != nil) != bad {
			t.Errorf("codeSteps(%q) = %v, want error %v", body, err, bad)
		}
	}
}
