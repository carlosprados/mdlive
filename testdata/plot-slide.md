---
title: Plotly en una diapositiva
lang: es
mdlive: {style: slides}
---

## Una línea de texto encima

La superficie de cobertura, con una sola línea de texto encima.

```plotly
data:
  - type: surface
    source: cobertura
    x: x
    y: y
    z: rssi
    colorbar: {title: {text: dBm}}
layout:
  scene:
    xaxis: {title: {text: x (m)}}
    yaxis: {title: {text: y (m)}}
    zaxis: {title: {text: RSSI (dBm)}}
```
