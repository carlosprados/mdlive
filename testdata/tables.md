---
title: Tablas interactivas
subtitle: Fixture sintético de mdlive
lang: es
---

La flota tiene {{data.flota[GW-05].nodos}} nodos en su pasarela mayor.

## Tabla de datos con total

```table
source: flota
columns: {id: Pasarela, modelo: Modelo, region: Región, nodos: Nodos, consumo: {label: Consumo, unit: W, decimals: 1}}
sort: -nodos
total: [nodos, consumo]
caption: Pasarelas por número de nodos
```

## Un fichero entero, con búsqueda

![Ventas mensuales por región](data/ventas.csv)

## Tabla escrita a mano

| Fase | Inicio | Coste (€) |
|---|---|---:|
| Piloto | marzo | 12.500 |
| Despliegue | junio | 148.000,50 |
| Operación | octubre | 9.750 |
| Cierre | diciembre | — |

## Gráfico con los datos de la tabla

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
