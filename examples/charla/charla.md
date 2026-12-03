---
title: La flota en noviembre
subtitle: Revisión mensual de operaciones
author: Equipo de Operaciones
date: "30 de noviembre de 2026"
lang: es
mdlive:
  brand: none
  style: slides            # a talk: every slide must fit the screen, or the build stops
  duration: 10             # minutes: the speaker's window (S) says if you run behind
---

<!-- The same syntax as mdbrand's decks (mdbrand example charla): # opens a
section with a cover, ## is one slide. P or the button presents, the arrows
or a clicker step through, S opens the speaker's notes, O every slide, ?
the keys, Esc returns to the page. -->

# Dónde estamos

## Cifras del mes

```kpi
- label: Nodos en la pasarela mayor
  value: data.flota[GW-05].nodos
  delta: 12.5
  delta_unit: "%"
- label: Consumo medio
  value: 13.65
  unit: W
  decimals: 1
  delta: -0.8
  delta_unit: W
  better: down
- label: Incidencias abiertas
  value: 14
  delta: 3
  better: down
```

. . .

Las cifras salen de `data/`, como en el informe: nada se copia a mano.

::: notes
Empezar por las incidencias: suben tres, y es lo que van a preguntar.
:::

## Ventas por región

```vegalite
{
  "data": {"url": "data/ventas.csv"},
  "height": 300,
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "mes", "type": "temporal", "title": "Mes",
          "axis": {"tickCount": {"interval": "month", "step": 1}}},
    "y": {"field": "importe", "type": "quantitative", "title": "Importe (€)"},
    "color": {"field": "region", "type": "nominal", "title": "Región"}
  }
}
```

::: notes
Pasar el puntero por la línea de Norte: el valor de cada mes sale solo.
:::

# Qué hacemos

## Pasarelas con más carga

:::: columns
::: column
```vegalite
{
  "data": {"name": "flota"},
  "height": 260,
  "params": [{"name": "minimo", "value": 500,
    "bind": {"input": "range", "min": 0, "max": 2000, "step": 50, "name": "Nodos mínimos "}}],
  "transform": [{"filter": "datum.nodos >= minimo"}],
  "mark": "bar",
  "encoding": {
    "x": {"field": "id", "type": "nominal", "title": null, "sort": "-y"},
    "y": {"field": "nodos", "type": "quantitative", "title": "Nodos"}
  }
}
```
:::
::: column
::: incremental
- GW-05 lleva el doble que la siguiente
- GW-03 y GW-01 se reparten el resto
- Mueve el deslizador: debajo de 500 no hay que actuar
:::
:::
::::

## Cobertura de la planta

```plotly
data:
  - type: surface
    source: cobertura
    x: x
    y: y
    z: rssi
    colorbar: {title: {text: dBm}}
layout:
  height: 440
  margin: {l: 0, r: 0, t: 0, b: 0}
```

::: notes
Girarla para enseñar el hueco de señal en la esquina sur.
:::

## Del sensor al informe

```d2
direction: right
pasarela: Pasarela
broker: Broker {shape: queue}
almacen: Almacén {shape: cylinder}
informe: Informe
pasarela -> broker: telemetría
broker -> almacen
almacen -> informe: mensual
```

## Cómo llega una lectura

```{.go code-line-numbers="1-4|6-8|10"}
func ingest(ctx context.Context, msg Message) error {
	reading, err := decode(msg.Payload)
	if err != nil {
		return fmt.Errorf("gateway %s: %w", msg.Gateway, err)
	}

	if reading.Value < minValid || reading.Value > maxValid {
		return errOutOfRange
	}

	return store.Append(ctx, msg.Gateway, reading)
}
```

::: notes
Un clic por bloque: primero se decodifica, luego se filtra, al final se guarda.
:::
