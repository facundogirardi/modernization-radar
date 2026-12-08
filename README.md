# modernization-radar

**¿Por dónde empiezo a migrar el mainframe?** El radar analiza fuentes **Natural**, **COBOL** y **JCL** y responde con datos: inventario, grafo de llamadas, linaje de datos entre jobs y programas, un puntaje de complejidad y acoplamiento por componente, y un **plan de migración en olas**. Para cada componente dice qué migrar ya, qué envolver con una API, qué rediseñar y qué código muerto retirar.

[![ci](https://github.com/facundogirardi/modernization-radar/actions/workflows/ci.yml/badge.svg)](https://github.com/facundogirardi/modernization-radar/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-React_19-3178C6?logo=typescript&logoColor=white)
![Cloud Run](https://img.shields.io/badge/Cloud_Run-escala_a_cero-4285F4?logo=googlecloud&logoColor=white)

**[Demo en vivo con un sistema de ejemplo](https://modernization-radar-copognmqpa-uc.a.run.app/#ejemplo)**

## El problema

Un sistema mainframe típico tiene cientos o miles de programas, jobs y copybooks acumulados durante décadas. Antes de traducir una línea hay que contestar:

- ¿Qué depende de qué? ¿Qué programas comparten archivos?
- ¿Qué se puede migrar ya con poco riesgo, y qué conviene no tocar hasta tener una red de seguridad?
- ¿Qué código ya no se usa y no hace falta migrar?
- ¿En qué orden?

Eso suele salir de planillas armadas a mano. El radar lo calcula a partir del código.

## Qué analiza

| | |
|---|---|
| **Dependencias** | `CALLNAT`, `FETCH`, `PERFORM` de subrutinas externas (resueltas por nombre de subrutina), `INCLUDE`, `USING` de áreas de datos y mapas en Natural; `CALL` (estático y dinámico), `COPY`, `EXEC CICS LINK/XCTL` en COBOL; programas que corre cada paso de JCL, incluidos **Natural batch** (stack `CMSYNIN`) y **DB2 por `IKJEFT01`** (`RUN PROGRAM`). |
| **Linaje de datos** | Archivos ADABAS por vista (`VIEW OF`, `READ/FIND/HISTOGRAM/GET`, `STORE/UPDATE/DELETE`), tablas DB2 (`EXEC SQL`), VSAM de CICS y datasets del JCL. Cruza los DD con `SELECT … ASSIGN` + modo de `OPEN` en COBOL y con los work files `CMWKFnn` de Natural; normaliza generaciones GDG. |
| **Complejidad** | Ciclomática aproximada, líneas de código, `GO TO`, `ALTER`, `REDEFINES`, `PERFORM THRU` y llamadas dinámicas, con rendimientos decrecientes (0-100). |
| **Acoplamiento** | Quién lo invoca (programas y jobs), a quién invoca, datos compartidos con otros componentes y si tiene pantallas (0-100). |
| **Código muerto** | Programas y subprogramas que nadie invoca ni ejecuta ningún JCL; copys y áreas de datos sin uso. Los programas online sin llamadores se tratan como puntos de entrada. |

## Las recomendaciones

```
 complejidad
     ▲
     │  Rediseñar         │  Núcleo crítico
     │  (complejo,        │  (complejo y acoplado:
     │   aislado)         │   envolver y rediseñar por partes)
  50 ┼────────────────────┼──────────────────────
     │  Migrar ya         │  Envolver con API
     │  (simple,          │  (simple, pero muchos
     │   poco acoplado)   │   dependen de él)
     └────────────────────┴──────────────────────▶ acoplamiento
                         50
```

- **Migrar ya**: traducir (por ejemplo con [legacy2go-ai](https://github.com/facundogirardi/legacy2go-ai)) y validar con pruebas de equivalencia.
- **Envolver con API**: exponerlo detrás de un proxy y migrar la implementación comparando respuestas en shadow ([strangler-proxy](https://github.com/facundogirardi/strangler-proxy)).
- **Rediseñar**: reescribir desde las reglas de negocio; traducir línea a línea arrastraría la complejidad.
- **Núcleo crítico**: envolver primero para cortar el acoplamiento, después rediseñar por partes.
- **Retirar**: confirmar con logs de ejecución y dar de baja.

## Las olas

El plan es un orden topológico del grafo de llamadas: primero lo que no depende de nada (los servicios compartidos), después quienes los usan. Los ciclos de llamadas se migran juntos (componentes fuertemente conexas, Tarjan). Lo complejo va una ola más tarde para llegar con las pruebas de equivalencia armadas. Los jobs pasan a Cloud Workflows / Cloud Run Jobs cuando migró su último programa, y los copys y áreas de datos se convierten con el primer programa que los usa.

## Uso

**Web**: subí archivos, una carpeta o un ZIP. El análisis es en memoria y no se guarda nada. Exporta el plan en Markdown, el inventario en CSV y el análisis completo en JSON.

**Línea de comandos** (sin subir nada a ningún lado):

```bash
cd backend
go run ./cmd/radar ../mis-fuentes          # tabla + olas
go run ./cmd/radar -json ../mis-fuentes    # análisis completo
go run ./cmd/radar                         # con el ejemplo incluido
```

**Local con el frontend**:

```bash
cd backend && go run ./cmd/server                    # API en :8080
cd frontend && npm install && npm run dev            # http://localhost:5173
```

## El ejemplo

[`backend/internal/samples/banco`](backend/internal/samples/banco) es un sistema **ficticio**, escrito para este proyecto, de préstamos y cuentas: 28 fuentes (Natural online y batch, COBOL batch, DB2 y CICS, copybooks, áreas de datos y 3 jobs). Incluye a propósito código muerto, `GO TO` y `ALTER`, subrutinas compartidas y archivos que pasan de Natural a COBOL y de vuelta.

## Arquitectura

```
backend/   Go
  internal/radar     parsers Natural/COBOL/JCL, resolución, linaje, puntajes, cuadrantes y olas
  internal/api       HTTP: /api/sample, /api/analyze (multipart o ZIP), límites y rate limit
  cmd/server         servidor (Cloud Run)
  cmd/radar          CLI
frontend/  React 19 + TypeScript + Vite, gráficos en SVG sin librerías
```

El parser de JCL viene de [mainframe-data-mcp](https://github.com/facundogirardi/mainframe-data-mcp). Corre en Cloud Run con escala a cero y despliegue sin claves (Workload Identity Federation): costo USD 0 dentro de la capa gratuita.

## Límites

Es análisis estático con heurísticas: no ve llamadas con el nombre en una variable (las cuenta y avisa), programas que arranca un scheduler sin JCL, ni transacciones definidas solo en CICS. Úsalo para priorizar y conversar el plan, no como verdad absoluta: los puntajes se validan con logs de ejecución reales.

## Flujo de trabajo con Git

- `main` es la rama estable: siempre compila y pasa los tests.
- Cada cambio se hace en una rama corta que sale de `main`, con un prefijo según el tipo: `feat/`, `fix/`, `docs/` o `chore/`.
- Los commits son chicos y describen qué cambia y por qué (por ejemplo, `fix: redondeo de importes negativos`).
- Se abre un Pull Request contra `main`. GitHub Actions corre `gofmt`, `go vet`, los tests del backend con `-race`, el build del frontend, el build de la imagen y una prueba de humo contra `/api/sample` y `/api/analyze`. Se mergea solo con el CI en verde.

```bash
git switch main && git pull
git switch -c feat/mi-cambio
# cambios + tests; antes de subir, lo mismo que corre el CI:
cd backend && gofmt -l . && go vet ./... && go test -race ./... && cd ..
cd frontend && npm ci && npm run build && cd ..
git add -A && git commit -m "feat: descripción del cambio"
git push -u origin feat/mi-cambio
gh pr create --fill
```

Cuando el CI de `main` termina en verde, el workflow `deploy` construye la imagen y la publica en **Cloud Run** (servicio `modernization-radar`) sin pasos manuales. También se puede lanzar a mano desde *Actions → deploy → Run workflow*. Para volver atrás, se revierte el commit (`git revert`) y el pipeline despliega la versión anterior.

## Licencia

MIT
