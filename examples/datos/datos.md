---
title: "Servicio para {{data.cliente.nombre}}"   # a placeholder in the front matter is quoted
author: Equipo de Preventa
lang: es
mdlive:
  brand: none
---

Los valores de esta página no están escritos a mano: salen de los ficheros de
`data/`, con la misma sintaxis que mdbrand, así que el mismo fichero da también
el PDF. Una clave que no existe para el build y nombra las que sí.

## Valores en el texto

El cliente tiene su sede en {{data.cliente.sede}}. La pasarela GW-05 da
servicio a {{data.flota[GW-05].nodos}} nodos y consume
{{data.flota[GW-05].consumo}} W.

{{data.cliente.condiciones}}

## Cifras clave

```kpi
- label: Nodos en GW-05
  value: data.flota[GW-05].nodos
- label: Consumo de GW-05
  value: data.flota[GW-05].consumo
  unit: W
```

## Una tabla filtrada, ordenada y con total

```table
source: flota
where: {region: Norte}             # equality only
columns: {id: Pasarela, modelo: Modelo, nodos: {label: Nodos, decimals: 0}, consumo: {label: Consumo, unit: W, decimals: 1}}
sort: -nodos                       # one field; - descends
total: [nodos, consumo]            # an exact Total row, kept last when sorting
caption: Pasarelas de la región Norte
```

## Unas filas elegidas

```table
source: flota
rows: [GW-05, GW-01]               # these, in this order
columns: {id: Pasarela, region: Región, nodos: {label: Nodos, decimals: 0}}  # decimals: 0 groups thousands: 3.125
```

## El fichero entero

Un enlace a un fichero de datos, solo en su línea, es el fichero como tabla:

![Todas las pasarelas](data/flota.yaml)

## Un gráfico con las mismas filas

```vegalite caption="Nodos por pasarela"
{
  "data": {"name": "flota"},
  "mark": "bar",
  "encoding": {
    "x": {"field": "id", "type": "nominal", "title": "Pasarela"},
    "y": {"field": "nodos", "type": "quantitative", "title": "Nodos"}
  }
}
```
