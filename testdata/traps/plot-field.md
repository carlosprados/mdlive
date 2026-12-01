---
title: Un campo que no está en los datos
lang: es
mdlive: {data: ../data}
---

<!-- expect: did you mean "rssi" -->

```plotly
data:
  - type: surface
    source: cobertura
    x: x
    y: y
    z: rsi
```
