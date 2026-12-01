---
title: Cobertura de la planta
subtitle: Señal y temperatura en tres dimensiones
lang: es
mdlive:
  brand: none
---

Los gráficos 3D se giran arrastrando, se acercan con la rueda y dan el valor
de cada punto bajo el puntero. Para un gráfico 2D, un bloque `vegalite`.

## Nivel de señal

La superficie se construye con las filas de `data/cobertura.csv`, una por
punto de la rejilla. Si falta un punto, el build para: Plotly dejaría un hueco
sin avisar.

```plotly caption="Nivel de señal (dBm) en la planta baja"
data:
  - type: surface
    source: cobertura               # data/cobertura.csv, as a table would name it
    x: x                            # its columns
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

```plotly caption="Temperatura de cada sensor"
data:
  - type: scatter3d
    mode: markers
    source: sensores
    x: x
    y: y
    z: z
    text: sensor                    # shown under the pointer
    marker:
      size: 5
      color: temperatura            # a column: one colour per value
      colorscale: Viridis
      colorbar: {title: {text: °C}}
layout:
  scene:
    xaxis: {title: {text: x (m)}}
    yaxis: {title: {text: y (m)}}
    zaxis: {title: {text: altura (m)}}
```
