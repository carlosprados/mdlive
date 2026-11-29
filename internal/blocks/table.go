package blocks

import (
	_ "embed"
	"encoding/json"
)

//go:embed table.js
var tableScript string

// TableScript makes the page's tables sortable and searchable. It reads
// numbers with the marks the data tables were printed with, so a Spanish
// "1.234,5" sorts as a number and not as text.
func TableScript(lang string) string {
	thousands, decimal := separators(lang)
	words := map[string]string{"search": "Search the table", "rows": "{n} of {m} rows", "sort": "Sort by"}
	if base(lang) == "es" {
		words = map[string]string{"search": "Buscar en la tabla", "rows": "{n} de {m} filas", "sort": "Ordenar por"}
	}
	cfg, _ := json.Marshal(map[string]any{"lang": lang, "thousands": thousands, "decimal": decimal, "words": words})
	return `<script type="application/json" id="mdlive-table-config">` + string(cfg) + "</script>\n" + tableScript
}
