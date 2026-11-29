<!-- expect: drew axes and no marks -->
# Gráfico vacío

```vegalite
{"data": {"values": [{"a": 1}, {"a": 2}]}, "transform": [{"filter": "datum.a > 5"}],
 "mark": "bar", "encoding": {"x": {"field": "a", "type": "quantitative"}}}
```
