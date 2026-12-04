package blocks

import (
	"encoding/json"
	"testing"
)

// A bare date is UTC to JavaScript and local to Vega's axis: the first month
// lost its tick in Madrid and every day shifted west of Greenwich.
func TestLocalDates(t *testing.T) {
	for _, c := range []struct{ name, spec, want string }{
		{"temporal", `{"data":{"values":[{"mes":"2026-01-01","n":1}]},"encoding":{"x":{"field":"mes","type":"temporal"}}}`, "2026-01-01T00:00"},
		{"time unit", `{"data":{"values":[{"mes":"2026-01-01"}]},"encoding":{"x":{"field":"mes","timeUnit":"yearmonth"}}}`, "2026-01-01T00:00"},
		{"nominal", `{"data":{"values":[{"mes":"2026-01-01"}]},"encoding":{"x":{"field":"mes","type":"nominal"}}}`, "2026-01-01"},
		{"utc unit", `{"data":{"values":[{"mes":"2026-01-01"}]},"encoding":{"x":{"field":"mes","type":"temporal","timeUnit":"utcyearmonth"}}}`, "2026-01-01"},
		{"utc scale", `{"data":{"values":[{"mes":"2026-01-01"}]},"encoding":{"x":{"field":"mes","type":"temporal","scale":{"type":"utc"}}}}`, "2026-01-01"},
		{"parsed", `{"data":{"values":[{"mes":"2026-01-01"}],"format":{"parse":{"mes":"date:'%Y-%m-%d'"}}},"encoding":{"x":{"field":"mes","type":"temporal"}}}`, "2026-01-01"},
		{"mixed", `{"data":{"values":[{"mes":"2026-01-01"},{"mes":"2026-02-01T10:00"}]},"encoding":{"x":{"field":"mes","type":"temporal"}}}`, "2026-01-01"},
		{"datasets", `{"datasets":{"d":[{"mes":"2026-01-01"}]},"data":{"name":"d"},"encoding":{"x":{"field":"mes","type":"temporal"}}}`, "2026-01-01T00:00"},
	} {
		var spec map[string]any
		if err := json.Unmarshal([]byte(c.spec), &spec); err != nil {
			t.Fatal(err)
		}
		localDates(spec)
		var rows []any
		if d, ok := spec["datasets"].(map[string]any); ok {
			rows = d["d"].([]any)
		} else {
			rows = spec["data"].(map[string]any)["values"].([]any)
		}
		if got := rows[0].(map[string]any)["mes"]; got != c.want {
			t.Errorf("%s: got %v, want %s", c.name, got, c.want)
		}
	}
}
