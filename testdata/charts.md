---
title: Gráficos interactivos
subtitle: Fixture sintético de mdlive
lang: es
---

## Barras con datos en línea

```vegalite caption="Incidencias por trimestre"
{
  "data": {"values": [
    {"t": "T1", "n": 42}, {"t": "T2", "n": 57}, {"t": "T3", "n": 38}, {"t": "T4", "n": 61}
  ]},
  "mark": "bar",
  "encoding": {
    "x": {"field": "t", "type": "nominal", "title": "Trimestre", "sort": null},
    "y": {"field": "n", "type": "quantitative", "title": "Incidencias"},
    "tooltip": [{"field": "t"}, {"field": "n"}]
  }
}
```

## Serie temporal desde un CSV con punto y coma

```vegalite caption="Ventas mensuales por región (€)"
{
  "data": {"url": "data/ventas.csv"},
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "mes", "type": "temporal", "title": "Mes"},
    "y": {"field": "importe", "type": "quantitative", "title": "Importe"},
    "color": {"field": "region", "type": "nominal", "title": "Región"},
    "tooltip": [{"field": "mes", "type": "temporal"}, {"field": "region"}, {"field": "importe", "format": ",.2f"}]
  },
  "params": [{"name": "zoom", "select": "interval", "bind": "scales"}]
}
```

## Fichero aparte

![Distribución de latencias](charts/latencia.vl.json)

## Selección que filtra otro gráfico

Arrastra sobre la dispersión: el gráfico de barras cuenta solo lo seleccionado.

```vegalite caption="Latencia frente a tráfico"
{
  "data": {"url": "data/dispositivos.json"},
  "vconcat": [
    {
      "width": 600,
      "params": [{"name": "brush", "select": "interval"}],
      "mark": "point",
      "encoding": {
        "x": {"field": "paquetes", "type": "quantitative", "title": "Paquetes/día"},
        "y": {"field": "latencia_ms", "type": "quantitative", "title": "Latencia (ms)"},
        "color": {"condition": {"param": "brush", "field": "tipo", "type": "nominal"}, "value": "grey"},
        "tooltip": [{"field": "dispositivo"}, {"field": "tipo"}]
      }
    },
    {
      "width": 600,
      "transform": [{"filter": {"param": "brush"}}],
      "mark": "bar",
      "encoding": {
        "x": {"aggregate": "count", "title": "Dispositivos"},
        "y": {"field": "tipo", "type": "nominal", "title": null}
      }
    }
  ]
}
```

## Un control que filtra

```vegalite caption="Sensores por encima de la temperatura elegida"
{
  "data": {"url": "data/sensores.csv"},
  "params": [{"name": "umbral", "value": 19,
    "bind": {"input": "range", "min": 17, "max": 23, "step": 0.5, "name": "Temperatura mínima "}}],
  "transform": [{"filter": "datum.temperatura >= umbral"}],
  "mark": "bar",
  "encoding": {
    "x": {"field": "planta", "type": "nominal", "title": "Planta"},
    "y": {"aggregate": "count", "title": "Sensores"}
  }
}
```

## Un ejemplo no se dibuja

````markdown
```vegalite
{"mark": "bar"}
```
````

Y tampoco un enlace en código: `![x](charts/latencia.vl.json)`.
