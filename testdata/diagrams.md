---
title: Diagramas
subtitle: Fixture sintético de mdlive
lang: es
---

## Arquitectura

```d2 caption="Flujo de una orden"
direction: down
cliente: Cliente
api: API {
  auth: Autenticación
  pedidos: Pedidos
}
cola: Cola {shape: queue}
worker: Worker
bd: Base de datos {shape: cylinder}
cliente -> api.auth: token
api.auth -> api.pedidos
api.pedidos -> cola: publica
cola -> worker: consume
worker -> bd: escribe
```

## Secuencia

```d2
shape: sequence_diagram
usuario: Usuario
web: Web
api: API
usuario -> web: abre el informe
web -> api: GET /informe
api -> web: 200 JSON
web -> usuario: página
```

## Fichero aparte con import

![Despliegue en planta](diagrams/planta.d2)
