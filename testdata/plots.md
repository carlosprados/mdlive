---
title: Gráficos 3D
subtitle: Fixture sintético de mdlive
lang: es
---

## Cobertura de la planta

La superficie se construye con las filas de `data/cobertura.csv`, una por
punto de la rejilla, con coma decimal.

```plotly caption="Nivel de señal (dBm) en la planta baja"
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

## Sensores del edificio

```plotly caption="Temperatura de cada sensor por planta"
data:
  - type: scatter3d
    mode: markers
    source: sensores
    x: x
    y: y
    z: z
    text: sensor
    marker:
      size: 5
      color: temperatura
      colorscale: Viridis
      colorbar: {title: {text: °C}}
layout:
  scene:
    xaxis: {title: {text: x (m)}}
    yaxis: {title: {text: y (m)}}
    zaxis: {title: {text: altura (m)}}
```

## Una rejilla escrita a mano

```plot3d
{"data": [{"type": "surface", "z": [[1, 2, 3], [2, 4, 6], [3, 6, 9.5]], "showscale": false}]}
```
