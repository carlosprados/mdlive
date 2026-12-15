---
title: Una charla con escenas
lang: es
mdbrand:
  style: slides
---

## El camino de una petición

```scene
d2: |
  direction: right
  cliente: Cliente
  fw: Cortafuegos
  api: API
  db: Base de datos
  cliente -> fw -> api -> db
steps:
  - packet: {path: [cliente, fw, api, db], label: "GET", outcome: ok, reply: "200"}
    say: "La petición llega y vuelve"
  - packet: {from: cliente, to: fw, label: "SYN", outcome: blocked}
    focus: [cliente, fw]
    say: "Y otra, cortada en la puerta"
```

::: notes
Primero la petición buena, luego la cortada.
:::

## La demo

```terminal
$ mdlive build charla.md
charla.html  (2.3 MB)
```
