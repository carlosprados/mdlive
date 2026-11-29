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

## Mermaid: flujo

```mermaid caption="Ciclo de un aviso"
flowchart TD
  subgraph planta[Planta]
    s[Sensor] --> g[Gateway]
  end
  g -->|MQTT| p[Plataforma]
  p --> d{¿Anomalía?}
  d -->|sí| a[Aviso]
  d -->|no| h[Histórico]
```

## Mermaid: secuencia

```mermaid
sequenceDiagram
  participant U as Usuario
  participant A as API
  U->>A: POST /orden
  Note right of A: valida y encola
  A-->>U: 202 Aceptada
```

## Mermaid: reparto

```mermaid
pie title Incidencias por origen
  "Red" : 42
  "Hardware" : 23
  "Software" : 18
  "Usuario" : 9
```

## Mermaid: estados

```mermaid
stateDiagram-v2
  [*] --> Apagado
  Apagado --> Activo: guardia on
  Activo --> Apagado: guardia off
  Activo --> Alerta: anomalía
  Alerta --> Activo: resuelta
```
