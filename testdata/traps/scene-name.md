---
title: Una escena con un nombre mal escrito
lang: es
---

<!-- expect: did you mean "cortafuegos" -->

```scene
d2: |
  cliente -> cortafuegos
steps:
  - packet: {from: cliente, to: cortafuego}
```
