---
title: Un quesito con etiquetas que no se leen
lang: es
---

<!-- expect: a label on a mark lies on the series colour -->

```vegalite
{"data": {"values": [
  {"zona": "Norte", "parte": 25}, {"zona": "Sur", "parte": 40},
  {"zona": "Este", "parte": 20}, {"zona": "Oeste", "parte": 15}]},
 "encoding": {"theta": {"field": "parte", "type": "quantitative", "stack": true},
              "color": {"field": "zona", "type": "nominal"}},
 "layer": [
   {"mark": {"type": "arc", "outerRadius": 120}},
   {"mark": {"type": "text", "radius": 80, "fontSize": 13},
    "encoding": {"text": {"field": "parte", "type": "quantitative"}}}]}
```
