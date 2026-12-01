---
title: Estado de la flota
subtitle: Informe de noviembre
author: Equipo de Operaciones
date: "30 de noviembre de 2026"     # free text: printed as written
lang: es                            # numbers print as 1.250,5, months in Spanish
mdlive:
  brand: none                       # the name of an mdbrand bundle to brand it
---

Una página para mandar en un solo fichero (`mdlive build informe.md`) o para
enseñar en una pantalla (`mdlive serve informe.md`). Abre en oscuro; el
interruptor de arriba la pasa a claro.

## Cifras clave

Las cifras salen de `data/`, como las tablas: nada se copia a mano.

```kpi caption="Situación a 30 de noviembre"
- label: Nodos en la pasarela mayor
  value: data.flota[GW-05].nodos
  delta: 12.5
  delta_unit: "%"
  note: frente a octubre
- label: Consumo medio
  value: 13.65
  unit: W
  decimals: 1
  delta: -0.8
  delta_unit: W
  better: down                      # a fall is good: green
- label: Incidencias abiertas
  value: 14
  delta: 3
  better: down
```

## Ventas

Pasa el puntero por la línea para ver cada valor; arrastra para hacer zoom y
haz doble clic para volver.

```vegalite caption="Ventas mensuales por región (€)"
{
  "data": {"url": "data/ventas.csv"},
  "params": [{"name": "zoom", "select": "interval", "bind": "scales"}],
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "mes", "type": "temporal", "title": "Mes",
          "axis": {"tickCount": {"interval": "month", "step": 1}}},
    "y": {"field": "importe", "type": "quantitative", "title": "Importe (€)"},
    "color": {"field": "region", "type": "nominal", "title": "Región"}
  }
}
```

## Pasarelas

Cualquier tabla se ordena pulsando su cabecera.

```table
source: flota
columns: {id: Pasarela, modelo: Modelo, region: Región, nodos: {label: Nodos, decimals: 0}, consumo: {label: Consumo, unit: W, decimals: 1}}
sort: -nodos
total: [nodos, consumo]
caption: Pasarelas por número de nodos
```

Un control en el gráfico filtra lo que dibuja: mueve el deslizador.

```vegalite caption="Pasarelas con al menos los nodos elegidos"
{
  "data": {"name": "flota"},
  "params": [{"name": "minimo", "value": 500,
    "bind": {"input": "range", "min": 0, "max": 2000, "step": 50, "name": "Nodos mínimos "}}],
  "transform": [{"filter": "datum.nodos >= minimo"}],
  "mark": "bar",
  "encoding": {
    "x": {"field": "id", "type": "nominal", "title": "Pasarela", "sort": "-y"},
    "y": {"field": "nodos", "type": "quantitative", "title": "Nodos"}
  }
}
```

## Cómo llegan los datos

```d2 caption="De la pasarela al informe"
direction: down
pasarela: Pasarela
broker: Broker {shape: queue}
almacen: Almacén {shape: cylinder}
informe: Informe
pasarela -> broker: telemetría
broker -> almacen: escribe
almacen -> informe: consulta mensual
```
