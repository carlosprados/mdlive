---
title: Arquitectura del servicio
subtitle: Cómo viaja un aviso de la planta al operador
author: Equipo de Plataforma
lang: es
mdlive:
  brand: none
---

Los diagramas se dibujan al compilar, uno para cada tema, con los colores de la
marca. Uno que no se lee (letras de menos de 11 px una vez encajado en la
columna) para el build y dice cómo arreglarlo.

## Componentes

D2 para la arquitectura: contenedores, formas y flechas con texto.

```d2 caption="Del sensor al operador"
direction: down
planta: Planta {
  sensor: Sensor
  pasarela: Pasarela
  sensor -> pasarela: Modbus
}
nube: Plataforma {
  broker: Broker {shape: queue}
  reglas: Motor de reglas
  bd: Histórico {shape: cylinder}
  broker -> reglas
  broker -> bd
}
operador: Operador {shape: person}
planta.pasarela -> nube.broker: MQTT
nube.reglas -> operador: aviso
```

## Un aviso, paso a paso

Mermaid para secuencias, estados y flujos rápidos.

```mermaid caption="Ciclo de un aviso"
sequenceDiagram
  participant S as Sensor
  participant P as Plataforma
  participant O as Operador
  S->>P: lectura fuera de rango
  Note right of P: la regla se cumple 3 veces seguidas
  P->>O: aviso
  O-->>P: reconocido
```

## Estados de un aviso

```mermaid
stateDiagram-v2
  [*] --> Abierto
  Abierto --> Reconocido: el operador lo ve
  Reconocido --> Cerrado: resuelto
  Abierto --> Cerrado: vuelve a rango
```
