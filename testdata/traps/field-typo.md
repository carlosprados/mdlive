<!-- expect: did you mean "importe" -->
# Campo mal escrito

```vegalite
{"data": {"values": [{"mes": "ene", "importe": 12}, {"mes": "feb", "importe": 19}]},
 "mark": "bar",
 "encoding": {"x": {"field": "mes", "type": "nominal"}, "y": {"field": "imprte", "type": "quantitative"}}}
```
