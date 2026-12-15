---
title: Escenas
lang: es
---

## Una petición legítima y un intruso

```scene caption="Quién llega a la base de datos"
d2: |
  direction: right
  cliente: Cliente
  intruso: Intruso
  fw: Cortafuegos
  api: API
  db: Base de datos
  cliente -> fw: HTTPS
  intruso -> fw
  fw -> api
  api -> db
steps:
  - packet: {path: [cliente, fw, api, db], label: "GET /lecturas", outcome: ok, reply: "200 OK"}
    say: "El cliente pide sus lecturas y la respuesta vuelve por el mismo camino"
    log: "09:40 cliente 198.51.100.4 → /lecturas 200"
  - packet: {from: intruso, to: fw, label: "SYN", outcome: blocked}
    speed: 0.5
    focus: [intruso, fw]
    say: "Una IP fuera de la lista: el cortafuegos la corta sin responder"
    log: "09:41 intruso 203.0.113.7 denegado: origen no permitido"
  - packet: {path: [cliente, fw, api], label: "clave ✗", outcome: rejected}
    repeat: 5
    count: {on: api, label: "intentos", of: 5}
    say: "Cinco claves erróneas: el contador llega a cinco"
  - state: {api: degraded}
    badge: {on: api, text: "cuenta bloqueada"}
    dim: [db]
    log: "09:42 cliente bloqueado tras 5 intentos"
  - zoom: [fw, api]
    highlight: [fw]
    say: "La cámara se acerca al borde de la red"
  - zoom: all
    state: {db: down}
    say: "La base de datos cae"
```

## Construir por partes

```scene
d2: |
  direction: right
  web: Web
  cola: Cola
  worker: Worker
  almacen: Almacén
  web -> cola -> worker -> almacen
steps:
  - show: [web]
  - show: [cola]
  - show: [worker, almacen]
  - at: web
  - at: cola
  - at: worker
```

## Una secuencia

```scene caption="Una lectura, mensaje a mensaje"
d2: |
  flujo: {
    shape: sequence_diagram
    cliente: Cliente
    api: API
    db: BD
    cliente -> api: GET /lecturas
    api -> db: SELECT
    db -> api: filas
    api -> cliente: 200 OK
  }
speed: 0.8
steps:
  - show: ["flujo.cliente -> flujo.api"]
    packet: {from: flujo.cliente, to: flujo.api, label: "GET"}
  - show: ["flujo.api -> flujo.db"]
    packet: {from: flujo.api, to: flujo.db, label: "SELECT"}
  - show: ["flujo.db -> flujo.api"]
  - show: ["flujo.api -> flujo.cliente"]
```

## Antes y después

```scene
d2: |
  direction: right
  oficina: Oficina
  red: Red interna
  oficina -> red: VPN
  layers: {
    despues: {
      oficina: Oficina
      api: API
      oficina -> api: un solo punto
    }
  }
steps:
  - say: "Con la VPN, la oficina ve la red entera"
  - board: despues
    say: "Con el proxy, solo un punto"
```

## Un terminal

```terminal title="demo" speed=0.7
$ mdlive build informe.md
informe.html  (2.3 MB, brand none)
$ mdlive serve informe.md
serving http://127.0.0.1:20431/
```

## Una gráfica por pasos

```vegalite steps=2
{
  "params": [{"name": "step", "value": 0}],
  "data": {"values": [{"mes": "ene", "v": 3}, {"mes": "feb", "v": 5}, {"mes": "mar", "v": 4}]},
  "mark": "bar",
  "encoding": {
    "x": {"field": "mes", "type": "nominal", "sort": null},
    "y": {"field": "v", "type": "quantitative"},
    "opacity": {"condition": {"test": "datum.mes === 'ene' || step >= 1 && datum.mes === 'feb' || step >= 2", "value": 1}, "value": 0.15}
  }
}
```
