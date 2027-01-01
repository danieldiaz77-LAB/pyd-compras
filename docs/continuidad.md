# Bitácora de continuidad: pyd-compras

Registro de avances para el equipo y para quien revise el repositorio. Cada entrada indica fecha, rama y SHA, qué cambió, comandos con su resultado, decisiones o bloqueos y siguiente paso.

## 2026-11-29: creación del repositorio desde la plantilla del Grupo 5

- **Rama:** `main`. **Base:** `d86ac89dfb411a554b8138a36b92fc6e2cf81a04` ("Initial commit", README de una línea creado por GitHub). Nuestro commit va encima, sin reescribir el historial.
- **Plantilla:** `danieldiaz77-LAB/pingeso-grupo5`, `main` en `8460c02c8fd4d4dbe8e93d1d461f46cb58683b26`. Incluye el PR #3 (`5979582`, versiones por seguridad): `git merge-base --is-ancestor 5979582 HEAD` → exit 0.
- **Estado:** cambios en el working tree, **sin commit**. El commit y el push los hace Daniel.

### 1. Revisión previa (solo lectura)

| Revisión                   | Resultado                                                                                                                                              |
| :------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Carpeta de trabajo         | `C:\dev\pyd-bazar`, fuera de OneDrive (`C:\Users\danie\OneDrive`), vacía                                                                               |
| Material                   | Requisitos FINAL.docx y `prototipo` presentes (21 pantallas: 20 rutas en `src/App.tsx` líneas 22-41 + Ingreso); 2727 archivos, ninguno solo en la nube |
| DAS oficial                | Faltaba en la primera revisión; Daniel lo agregó. Dice Go 1.26.5 (línea 61) y Vite 8.1.5 (línea 82). SHA-256 `67FB1F97…F89A`                           |
| DAS versiones actualizadas | Go 1.26.11 y Vite 8.1.6, con anexo del PR #3. SHA-256 `A1154433…F05B`                                                                                  |
| Herramientas del Grupo 5   | 7,57 GB en total (≈6 GB son cachés)                                                                                                                    |
| Git                        | 2.53.0.windows.1, `core.longpaths=true`                                                                                                                |
| GitHub                     | `pingeso-grupo5` main `8460c02`, `pyd-compras` main `d86ac89`                                                                                          |
| Opcionales                 | WSL: Ubuntu y docker-desktop (v2, detenidas). Docker 29.2.1 instalado, motor apagado                                                                   |

### 2. Herramientas locales (`C:\dev\pyd-bazar\.tools`)

- **Se copió** con robocopy, desde la copia del Grupo 5: `node-v22.22.0-win-x64`, `go1.26.11`, `pnpm`, `gitleaks` y `actionlint`. Mismos archivos y bytes que el origen en las 5 carpetas.
- **Se crearon** `gopath` y `gocache` vacías; Go las llena solo.
- **No se copió:**
  - `gocache`, `gopath` y `trivy-cache` (son cachés que se regeneran);
  - `go`, que es Go 1.26.5 y ya no se usa;
  - `playwright`, porque ni `scripts/entorno-local.ps1` ni `apps/web/playwright.config.ts` la usan; solo la usó un script temporal del Grupo 5.
- **Verificación desde el destino:** node v22.22.0, pnpm 10.13.1, go1.26.11 windows/amd64, gitleaks 8.30.1, actionlint 1.7.7.
- `.tools\pnpm\package.json` dice `^10.13.1`; la versión instalada es 10.13.1. No se cambió. El README instala pnpm con `--save-exact`.
- En el computador de Daniel, `pyd-compras\.tools` es un acceso local a esa carpeta. Git lo ignora: `git check-ignore -v` → `.gitignore:8:.tools/`.

### 3. Qué se copió de la plantilla

- **Se copiaron** los archivos versionados de la plantilla (`git ls-files`, 203 en total): 102, más `.gitignore`.
- **Se excluyeron** 101: `README.md`, `docs/evidencias/` (79), `docs/integracion/` (15), `docs/referencias/` (DAS modificado por el PR #3, SHA-256 distinto del oficial), `docs/pr-hito0.md`, `docs/pipeline-hito0.md`, `docs/actualizaciones-pendientes.md` y `docs/sonar-das.md`. `.git`, `.tools`, `node_modules`, `coverage` y `.tmp` no están versionados.
- **Se agregaron** en `docs/referencias/`, sin cambios y comprobados con SHA-256 idéntico al material:
  - `DAS — Desarrollo de Microservicios.md` (oficial);
  - `DAS — Desarrollo de Microservicios (versiones actualizadas).md`.

### 4. Código de ejemplo eliminado

- **Web:** `src/componentes/ejemplos/` (7 archivos), `tests/ejemplos-api.test.ts`, `tests/lista-ejemplos.test.tsx`, `tests/utilidades.test.ts`, `tests/mocks.test.ts`, `e2e/ejemplos.spec.ts` y `src/mocks/datos.ts`. `src/mocks/handlers.ts` queda como lista vacía para los mocks de compras. En `src/app.tsx` se quitó el componente y la frase de ejemplos; el título y el texto que exigen `app.test.tsx` e `inicio.spec.ts` no cambian.
- **API:**
  - `internal/api/ejemplos.go`, `internal/service/` (2 archivos) e `internal/store/`;
  - `internal/repository/`: se borró y sqlc lo regeneró;
  - `db/migrations/202611080001_crear_ejemplos.sql`, `db/queries/ejemplos.sql` y `db/seed/`;
  - `e2e/ejemplos_proceso_test.go` con sus golden `ejemplos-proceso.golden.md` y `listar_ejemplos.golden.json`;
  - `e2e/ejemplos_handler_test.go`, cuya parte técnica pasó a `e2e/entorno_test.go`.
- **Cableado:** `api.Nueva(base, ambiente)` ya no recibe el servicio de ejemplos (`salud.go`, `cmd/api/main.go`, `cmd/openapi/main.go`). Se quitó el objetivo `seed` de `apps/api/Makefile`.
- **Base técnica que queda:** salud, auth, middleware, errores, config, spa-server y la migración 00001.
- **Query técnica:** se agregó `db/queries/base_tecnica.sql` (`VersionServidor`) porque sqlc v1.29.0 exige al menos una query. Sin ella, `pnpm codegen` falla con "error parsing queries: no queries contained in paths". Opción aprobada por Daniel; se reemplaza por la primera query real de compras.

### 5. Checks que cambiaron

Daniel aprobó el "reemplazo equivalente": cada check exige lo mismo que antes y no se baja ni se salta nada. Las pruebas de rotura se hicieron en copias dentro de `.tmp\` (script en el scratchpad de la sesión, fuera del repo).

| Check                                                    | Cambio                                                                                                                                                                           | Por qué exige lo mismo                                                                                                                                                                                                                                                         | Prueba de rotura                                                                                                                                           |
| :------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/contrato.mjs:14`                                | Marca `^  /api/v1/ejemplos:` → `^  /healthz:`                                                                                                                                    | Sigue exigiendo una ruta que solo registra el código; la garantía fuerte (`git diff` después de `pnpm codegen`) no cambia                                                                                                                                                      | Línea 14 evaluada contra el contrato real: pasa; contra una copia sin `/healthz`: falla                                                                    |
| `internal/api/auth_test.go` (11 casos)                   | Ruta `/api/v1/ejemplos` → `/api/v1/protegida`                                                                                                                                    | El destino es un handler falso; la ruta solo tiene que ser no pública                                                                                                                                                                                                          | `/api/v1/protegida` agregada a `rutasPublicas` en la copia → `esperado 401, recibido 204`, exit 1                                                          |
| `internal/api/middleware_test.go`                        | Misma ruta                                                                                                                                                                       | La ruta es indiferente; se prueba que el 500 no expone detalles                                                                                                                                                                                                                | 500 con el detalle del pánico en la copia → `cuerpo inesperado: … "detail":"detalle interno /ruta/secreta"`, exit 1                                        |
| `e2e/spa_test.go` (TestSPA)                              | `/api/ejemplo` → `/api/v1/recurso`                                                                                                                                               | Prueba que `/api/*` se reenvía al backend con la misma ruta                                                                                                                                                                                                                    | Proxy solo para `/api/v2/` en la copia → `/api/v1/recurso: 200 pagina tecnica`, exit 1                                                                     |
| `e2e/autenticacion_test.go` y su golden                  | Ruta protegida `/api/v1/ejemplos` → `/api/openapi.json`; golden "Ejemplos sin token" → "Ruta protegida sin token"                                                                | `/api/openapi.json` existe en `API_ENV=test` y no es pública: mismos 4 casos contra el binario real (401, 401, 401 y 200)                                                                                                                                                      | **No ejecutada**: necesita Linux y PostgreSQL 17.11. Rotura propuesta: agregar `/api/openapi.json` a `rutasPublicas` y ver fallar el caso 401 sin token    |
| `e2e/entorno_test.go`, `levantarEntorno`                 | Esquema `ejemplos_*` → `e2e_*`; exige solo `goose_db_version` (antes también la tabla `ejemplos`) y además que la migración 1 quede aplicada; sin seed; devuelve también el pool | Sigue probando que Goose migró dentro del esquema de prueba; la versión aplicada reemplaza la evidencia de DDL                                                                                                                                                                 | **No ejecutada** (Linux y PostgreSQL). Rotura propuesta: quitar `GOOSE_TABLE`/`search_path` de la URL de Goose y ver fallar "migración fuera del esquema"  |
| `e2e/entorno_test.go`, `TestAislamientoDeEsquemas`       | En vez de crear un ejemplo por la API, crea la tabla `sonda_aislamiento` con una fila en el esquema 1. El 1 la ve; el 2 no; ambos `/readyz` 200                                  | Sigue demostrando que dos entornos simultáneos solo comparten la instancia de PostgreSQL                                                                                                                                                                                       | **No ejecutada** (Linux y PostgreSQL). Rotura propuesta: el pool del entorno 2 con el `search_path` del 1, y ver fallar "datos compartidos entre esquemas" |
| `scripts/tareas.mjs:147-155`, tests obligatorios del e2e | De 11 a 7: salen solo `TestEjemplosBinarioReal`, `TestListarEjemplosContraLaBaseDeDatos`, `TestCrearEjemploYVerificarloEnElListado` y `TestCrearEjemploRechazaNombreEnBlanco`    | Esos 4 probaban código borrado. Quedan `TestSaludReal`, `TestServidorWebReal`, `TestContratoDelBinario`, `TestAutenticacionBinarioReal`, `TestRechazosDeArranque`, `TestSaludYDisponibilidad` y `TestAislamientoDeEsquemas`. La regla que impide aprobar por omisión no cambia | `go test -tags=e2e -list '.*' ./e2e` lista los 7                                                                                                           |

### 6. Cambio de nombre

- **Módulo Go:** `github.com/danieldiaz77-LAB/pyd-compras/apps/api` (`go.mod` y 7 imports).
- **package.json:** `pyd-compras` en la raíz y `@pyd-compras/web` en `apps/web`. El lockfile no cambia, porque pnpm identifica los proyectos por carpeta.
- **Compose:** `name: pyd-compras` en `docker-compose.yaml` y en `docker-compose.integracion.yaml`. Este último no tenía `name:`; agregarlo no cambia el comportamiento, porque hereda el del base y `-p` manda.
- **Sonar:** `sonar.projectKey=danieldiaz77-LAB_pyd-compras` en `sonar-project.properties` y en `scripts/sonar.mjs`; la organización sigue siendo `danieldiaz77-lab`.
- **Lo que queda:**
  - "grupo 5" solo aparece en el comentario genérico de `.env.example:1`;
  - "PINGESO" queda en el prefijo de seguridad `pingeso_integracion_` (CI, `tareas.mjs` y e2e) y en los títulos "Entorno técnico PINGESO" / "Base técnica PINGESO". Cambiar los títulos obliga a tocar `app.test.tsx`, `inicio.spec.ts` y el contrato.
- **Puertos:** quedan los marcadores `replace-with-51N0` y `replace-with-51N1` hasta tener el número de servicio.
- **Sin cambios:** versiones, umbrales, Quality Gate (80 % en código nuevo; el DAS pide 60 %), reglas de Trivy y `ci.yml`.

### 7. Versiones

`docs/versiones.md` documenta las actualizaciones respecto del DAS oficial: Go, x/text, x/sync (agregada; también la cambió el commit `5979582`), Goose, Vite, Vitest y coverage-v8.

También registra diferencias que no son de versión:

- Los SHA de `trivy-action` y `pnpm/action-setup`: el DAS cita el objeto del tag anotado y el workflow fija el commit (verificado con `git ls-remote`).
- `actions/upload-artifact` v4.6.2, que el DAS no menciona.
- El digest de `alpine:3.23.7`.

El DAS oficial no lista x/text ni x/sync. El valor anterior (v0.37.0 y v0.20.0) sale de `git diff 5979582^ 5979582 -- apps/api/go.mod`.

### 8. Verificación (Windows, PowerShell 5.1)

| Comando                                                                                              | Resultado                                                                                                          |
| :--------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------- |
| `. .\scripts\entorno-local.ps1; $env:GOTOOLCHAIN='local'`, luego `node -v`, `pnpm -v` y `go version` | v22.22.0, 10.13.1, go1.26.11 windows/amd64                                                                         |
| `pnpm install --frozen-lockfile`                                                                     | exit 0; "Lockfile is up to date"                                                                                   |
| `pnpm exec lefthook install`                                                                         | exit 0; hooks pre-commit y pre-push                                                                                |
| `pnpm codegen` (1.er intento)                                                                        | exit 1: sqlc "no queries contained in paths"                                                                       |
| `pnpm codegen` (con la query técnica)                                                                | exit 0; contrato solo con `/healthz` y `/readyz` (`get-healthz`, `get-readyz`), 0 apariciones de "ejemplo"         |
| `go mod tidy -diff`                                                                                  | exit 0, sin diferencias; no hizo falta `go mod tidy`                                                               |
| `pnpm verify` (1.er intento)                                                                         | exit 1: prettier en `docs/versiones.md` y `README.md` (el de GitHub); se aplicó `prettier --write` solo a esos dos |
| `pnpm verify`                                                                                        | exit 0. Vitest: 2 archivos, 3 pruebas; Go: `e2e`, `internal/api` e `internal/config` ok; build web y API ok        |
| `pnpm test:mutation`                                                                                 | exit 0; la protección de readiness rota falla con 200 en vez de 503                                                |
| `pnpm test:api`                                                                                      | exit 0                                                                                                             |
| `go vet -tags=e2e ./...`                                                                             | exit 0 (los e2e reescritos compilan)                                                                               |
| gitleaks (85 archivos candidatos al commit, uno por uno, y `gitleaks git .`)                         | 0 hallazgos; historial: 1 commit, "no leaks found"                                                                 |
| `pnpm test:e2e:api`                                                                                  | **No ejecutado**: necesita Linux y Docker; lo cubre la CI                                                          |

**Cobertura:**

- **Go, medida sin e2e** (`go test -coverpkg=./cmd/...,./internal/...`, sin `internal/repository`, que Sonar excluye): **52,4 %** (121/231). Por archivo: `auth.go` 96 %, `errores.go` 100 %, `middleware.go` 100 %, `salud.go` 87,5 %, `config.go` 100 %, `spa/servidor.go` 71,7 % y `cmd/*/main.go` 0 %.
- **Lo que lee Sonar** (`coverage.out`) sale solo de los e2e con binarios instrumentados (`tareas.mjs:97-169`), que son los que cubren `cmd/*/main.go`. La plantilla registró 90,91 % con ejemplos. Sin ejecutar el e2e no se puede afirmar si se llega al 80 % del Quality Gate: **queda por confirmar en la CI**. No se bajaron umbrales ni se excluyeron archivos.
- **Web:** 66,66 % de sentencias. `src/mocks/browser.ts` y `handlers.ts` quedan en 0 % porque `mocks.test.ts` era de ejemplos.

**Primer push** (paso "Compatibilidad contra base del PR o commit anterior del push"): `CONTRACT_BASE_SHA = github.event.before = d86ac89`, que no tiene `contracts/openapi.yaml`. `contrato.mjs` (líneas 42-45) imprime "Primera línea base…" y no falla. Así lo resolvía la plantilla; no hay que tocar `ci.yml`.

### 9. Decisiones

- Reemplazo equivalente de los checks que exigían ejemplos (Daniel, 2026-11-29).
- Query técnica `VersionServidor` para sqlc (Daniel, 2026-11-29).
- El README y `docs/integracion/` de la plantilla no se copian porque describen el proceso interno del Grupo 5.

### 10. Pendientes

| Responsable                        | Pendiente                                                                                                                  |
| :--------------------------------- | :------------------------------------------------------------------------------------------------------------------------- |
| Daniel                             | Hacer commit y push a `main`                                                                                               |
| Daniel                             | Crear el proyecto `danieldiaz77-LAB_pyd-compras` en SonarCloud y los secrets `SONAR_TOKEN` y `SONAR_HOST_URL`              |
| Daniel                             | Ruleset de protección de `main`                                                                                            |
| Daniel / curso                     | Número de servicio N para los puertos 51N0/51N1                                                                            |
| Daniel / curso                     | Confirmar o justificar `actions/upload-artifact` v4.6.2, que no está en el DAS                                             |
| Grupos de desarrollo               | Contratos para `contracts/externos/` (lista por grupo pendiente)                                                           |
| CI                                 | Ver si la cobertura de Go del e2e llega al 80 % del Quality Gate                                                           |
| Daniel (CI con Linux y PostgreSQL) | Pruebas de rotura de los 3 checks e2e: autenticación, `levantarEntorno` y aislamiento                                      |
| Daniel                             | Agregar a la lista obligatoria de `tareas.mjs` los tests del primer recurso real de compras, y reemplazar la query técnica |
| Daniel                             | Cobertura web de `src/mocks/` cuando existan los handlers de compras                                                       |
| Equipo                             | `scripts/verificar-versiones.py` (manual, fuera de la CI) toma el primer `DAS*.md` y ahora hay dos; revisar cuál debe leer |
| Equipo                             | En `pyd-bazar-app`, cualquier cambio al `ci.yml` o a los checks se propone antes de hacerlo                                |

### Siguiente paso

Daniel hace el commit y el push. Después: revisar la CI del primer push (`calidad`, `seguridad` e `imagen`) y la cobertura del e2e, y empezar el borrador del contrato de compras (Go/Huma con datos simulados) y `docs/modos-de-falla.md`.

## 2026-12-08: estado al cierre de sesión y decisiones del equipo

### Estado

- **Rama:** `main`. **SHA:** `5b2c202` ("Crear pyd-compras desde la plantilla del Grupo 5 (8460c02)"), igual a `origin/main` después de `git fetch --prune origin`. Working tree limpio, sin stash.
- **Hecho:**
  - repo creado desde la plantilla, sin ejemplos;
  - pipeline en verde (`calidad`, `seguridad` e `imagen`);
  - ruleset de `main` activo;
  - SonarCloud con el gate Sonar way.
- **No hecho:**
  - contrato de compras (el servicio solo expone `/healthz` y `/readyz`);
  - `docs/modos-de-falla.md` de compras;
  - `contracts/externos/`;
  - propuesta de `.github/dependabot.yml` (ignorar Go ≥ 1.27 y Node distinto de 22, y agrupar), que sigue sin aplicar;
  - número de servicio N.
- **Análisis de pyd-bazar-app:** `C:\dev\pyd-bazar\_analisis\plan-pyd-bazar-app.md`, fuera de los repos, del 30-11.

### PRs de Dependabot vistos

Ramas `dependabot/*` en el remoto, relacionadas con su PR por SHA (`git ls-remote origin 'refs/pull/*/head'`). 18 PR abiertos de Dependabot en cada repo (revisado en GitHub el 08/12).

|   PR   | Cambio                                        | Observación                                                            |
| :----: | :-------------------------------------------- | :--------------------------------------------------------------------- |
|  #14   | node 22.22.0 → 25.9.0 (`apps/web/Dockerfile`) | **No permitido por el DAS** (Node 22): cerrar con `@dependabot ignore` |
|  #15   | alpine 3.23.7 → 3.25.0 (migrate)              | Revisar                                                                |
| #2, #8 | distroless `f7f8f72` → `8ce6dd8` (api y web)  | Revisar                                                                |
|   #9   | sonarqube-scan-action 8.4.0 → 8.5.1           | Revisar                                                                |
|  #13   | setup-go 7.0.0 → 7.1.0                        | Revisar                                                                |
|  #17   | setup-node 7.1.0 → 7.2.0                      | Revisar                                                                |
|   #6   | upload-artifact 4.6.2 → 7.0.2                 | Revisar; esta acción tampoco está en el DAS                            |
|   #5   | pnpm/action-setup 6.1.0 → 6.1.1               | Revisar                                                                |
|  #12   | keyfunc 3.9.1 → 3.9.2                         | Revisar                                                                |
|   #7   | huma 2.34.1 → 2.41.0                          | Sube la directiva `go` a 1.26.10                                       |
|  #16   | golang-jwt 5.3.1 → 5.4.0                      | Revisar                                                                |
|  #10   | pgx 5.10.0 → 5.13.0                           | Revisar                                                                |
|  #22   | msw 2.15.0 → 3.0.8                            | Versión mayor                                                          |
|  #20   | react-dom y @types/react-dom                  | Revisar                                                                |
|  #19   | oxlint 1.75.0 → 1.96.0                        | Revisar                                                                |
|  #21   | @playwright/test 1.62.0 → 1.65.2              | Revisar                                                                |
|  #18   | @vitejs/plugin-react 6.0.4 → 6.3.1            | Revisar                                                                |

Toda subida de versión va en un PR propio, con aprobación y justificada respecto del DAS en `docs/versiones.md`.

### Decisiones del equipo

- **Se mantiene el plan de microservicios:** `pyd-compras` y `pyd-eventos` separados, y `pyd-bazar-app` por crear.
- **Despliegue:** una sola VM con Docker Compose, Caddy, un PostgreSQL con una base por servicio e imágenes de GHCR fijadas por SHA.
- **Base común:** solo se despliegan los servicios que PyD necesita. La tabla de derivación está por confirmar con el cliente.

### Próximos pasos

1. Revisar los PRs de Dependabot.
2. Copiar los contratos de los grupos de PINGESO-EJECU a `contracts/externos/`, empezando por G3, G8 y G9.
3. Hacer el contrato borrador en Go/Huma con datos simulados y `docs/modos-de-falla.md`.
4. Crear `pyd-bazar-app`.

## 2026-12-09: Dependabot pausado

- **Rama:** `chore/pausar-dependabot`, creada desde `main` en `5b2c202` (igual a `origin/main`).
- **Decisión:** Daniel, jefe de proyecto, pausa los PR de actualización de Dependabot para que el equipo se enfoque en el ensamblaje del 21/12. Es una pausa temporal: la configuración no se borra, porque el DAS exige Dependabot o Renovate.
- **Qué cambió:**
  - `.github/dependabot.yml`: `open-pull-requests-limit: 0` en las 5 entradas (github-actions, npm, gomod y docker en `/apps/api` y `/apps/web`), más un comentario que dice cómo reactivarlo. No cambió nada más.
  - `docs/versiones.md`: fila "Dependabot" en "Otras diferencias con el DAS oficial".
  - Esta bitácora: entrada del 08/12 (no se había subido) y responsables de los pendientes del 29/11.
- **Qué no cambia:** las alertas de seguridad siguen activas. Toda subida de versión sigue yendo en un PR propio, justificada en `docs/versiones.md`.
- **Para reactivar:** quitar `open-pull-requests-limit: 0` de cada entrada.

### Siguiente paso

1. Daniel hace commit, push y el PR; después del merge, cierra los 18 PR abiertos de Dependabot y borra sus ramas con `gh pr close --delete-branch`.
2. Mismo cambio en `pyd-eventos`.

## 2026-12-09: parche de Alpine en la imagen migrate

- **Rama:** `fix/parche-alpine-migrate`, creada desde `main` en `5b2c202` (igual a `origin/main`).
- **Problema:** en el PR #23 falla el check `imagen`, en el paso "Trivy migrate". La base `alpine:3.23.7` trae 7 hallazgos HIGH con arreglo disponible:
  - `busybox`, `busybox-binsh` y `ssl_client` 1.37.0-r30 → corregidos en 1.37.0-r31 (CVE-2026-140044);
  - `libcrypto3` y `libssl3` 3.5.9-r0 → corregidos en 3.5.10-r0 (CVE-2026-107494 y CVE-2026-124709).

  No tiene relación con el cambio del PR #23: pasaría igual en `main`.

- **Decisión:** mantener `alpine:3.23.7` con su digest y actualizar solo esos 5 paquetes, con versiones fijas, desde la rama v3.23. El Grupo 5 (`PINGESO-EJECU/ejecu-ranking-grupo5`, commit `b361653`) subió a `alpine:3.24.4`; aquí no hizo falta cambiar de base.
- **Qué cambió:**
  - `apps/api/Dockerfile.migrate`: bajo el `FROM` de runtime, `RUN apk add --no-cache busybox=1.37.0-r31 busybox-binsh=1.37.0-r31 ssl_client=1.37.0-r31 libcrypto3=3.5.10-r0 libssl3=3.5.10-r0`, con un comentario. Va antes de `USER 65532:65532`, porque `apk` necesita root.
  - `docs/versiones.md`: fila "Paquetes de Alpine en la imagen migrate" en "Actualizaciones".
  - Esta bitácora: "prototipo" y responsables de los pendientes del 29/11, igual que en el PR #23.

### Verificación (Windows, Docker 29.2.1, contenedores temporales con `--rm`)

| Comando                                                                                                                                  | Resultado                                                                                                                                                 |
| :--------------------------------------------------------------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `docker run --rm alpine:3.23.7@sha256:ff7f0c72… sh -c "apk update -q && apk policy busybox busybox-binsh ssl_client libcrypto3 libssl3"` | Instaladas 1.37.0-r30 y 3.5.9-r0; disponibles 1.37.0-r31 y 3.5.10-r0 en `https://dl-cdn.alpinelinux.org/alpine/v3.23/main`                                |
| hadolint v2.15.1 (`--failure-threshold error`, como en la CI)                                                                            | exit 0, sin avisos                                                                                                                                        |
| `docker build --pull -f apps/api/Dockerfile.migrate -t pyd-compras-migrate:parche .`                                                     | exit 0                                                                                                                                                    |
| `apk list --installed` dentro de la imagen                                                                                               | `busybox`, `busybox-binsh` y `ssl_client` 1.37.0-r31; `libcrypto3` y `libssl3` 3.5.10-r0; la imagen corre como `uid=65532`                                |
| Trivy 0.76.1 `image --scanners vuln,secret --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1` (sobre `docker save` de la imagen)   | exit 0: 0 vulnerabilidades en Alpine y en `goose` (el primer intento cortó por tiempo; se repitió con `--timeout 20m`)                                    |
| Prueba de rotura: el mismo Trivy sobre la base `alpine:3.23.7` sin el parche                                                             | exit 1: los 7 HIGH de la CI (CVE-2026-140044 en `busybox`, `busybox-binsh` y `ssl_client`; CVE-2026-107494 y CVE-2026-124709 en `libcrypto3` y `libssl3`) |

### Siguiente paso

1. Daniel hace commit, push y el PR; cuando esté en `main`, el PR #23 se actualiza con `main` y su check `imagen` debería pasar.
2. Mismo parche en `pyd-eventos`.

## 2026-12-10: contratos externos

- **Rama:** `feat/contratos-externos`, creada desde `main` en `7ae1737` (igual a `origin/main`, después del merge del PR #23).
- **Qué cambió:**
  - `contracts/externos/`: copias fijas de los contratos de G3 (productos), G8 (stock) y G6 (base técnica), descargadas sin editar desde un commit fijo de cada repo. Contra ellas se programan los mocks de MSW.
  - `contracts/externos/README.md`: para qué sirve la carpeta, la tabla con repo, commit, SHA-256 y qué usamos de cada contrato, cómo actualizar uno y las preguntas abiertas.
  - `.prettierignore`: `contracts/externos/`, para que nadie reformatee las copias.
- **Qué no cambió:** `ci.yml`, `sonar-project.properties`, `contracts/openapi.yaml` y el código.

### Contratos fijados

| Grupo | Archivo                        | Commit     | SHA-256                 |
| :---- | :----------------------------- | :--------- | :---------------------- |
| G3    | `g3-productos.openapi.yaml`    | `faf4642…` | `6ba8293a…f90735384`    |
| G8    | `g8-stock.openapi.yaml`        | `c47183d…` | `2556fbc2…70554e0c1d77` |
| G6    | `g6-base-tecnica.openapi.yaml` | `1685b34…` | `bd7040dd…7688b8644940` |

Valores completos en `contracts/externos/README.md`. Los 3 tienen fin de línea LF, así que `.gitattributes` (`eol=lf`) no cambia sus bytes al hacer commit.

### Qué herramientas leen `contracts/`

| Herramienta                                          | Efecto sobre `contracts/externos/`                                                                                                                                |
| :--------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pnpm format` (dentro de `pnpm verify`)              | Sin la línea en `.prettierignore` fallaba en los 3 contratos (`prettier --check --ignore-path .no-existe`: exit 1). Con ella, los salta                           |
| `lefthook` pre-commit (`prettier --write`)           | Sin el ignore los habría reformateado al hacer commit y cambiado su SHA-256. Prettier respeta `.prettierignore` también con archivos explícitos                   |
| `scripts/contrato.mjs generated` (`check:generated`) | Revisa toda la carpeta `contracts`: falla si hay archivos sin seguimiento o diferencias con `HEAD`. Pasa una vez hecho el commit; antes del commit falla en local |
| `codegen`, `check:contract` (oasdiff), e2e           | Solo leen o escriben `contracts/openapi.yaml`; no tocan `externos/`                                                                                               |
| gitleaks (pre-commit y CI)                           | `gitleaks dir contracts/externos`: "no leaks found"                                                                                                               |
| Trivy fs (`misconfig`, `secret`)                     | Trivy 0.76.1 sobre la carpeta: exit 0; `misconfig` no reconoce archivos OpenAPI y `secret` no encuentra nada                                                      |
| oxlint, `arquitectura.mjs`, Sonar, hadolint          | No leen `contracts/` (`apps/web/src`, `sonar.sources` y Dockerfiles)                                                                                              |

### Verificación (Windows, PowerShell 5.1)

| Comando                                                                                      | Resultado                                                                                                     |
| :------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------ |
| `curl.exe -sSfL -o contracts/externos/<archivo> <url>` (3 archivos)                          | exit 0 en los 3                                                                                               |
| `Get-FileHash -Algorithm SHA256`                                                             | Los 3 coinciden con el valor esperado                                                                         |
| `pnpm verify`                                                                                | exit 0: prettier ok; Go `e2e`, `internal/api` e `internal/config` ok; Vitest 2 archivos, 3 pruebas; builds ok |
| `pnpm format` (todo el repo) y `prettier --check --ignore-path .no-existe` del README        | exit 0 en los dos                                                                                             |
| Búsqueda de términos prohibidos con `git grep --untracked` (repo completo y archivos nuevos) | Sin resultados                                                                                                |

### Preguntas abiertas

- **G3:** si el formato del SKU queda fijo como `BEB-000001`, y si sus rutas van a exigir sesión (su contrato no declara autenticación).
- **G8:** si habrá ubicaciones y traslados (hoy solo `entrada`, `salida` y `ajuste`). `Idempotency-Key` ya es obligatorio en `POST /api/v1/movimientos`; falta saber cuánto tiempo se guarda cada clave.

### Siguiente paso

1. Daniel hace commit, push y el PR.
2. Mocks de MSW para G3, G8 y G6 a partir de estos contratos.
3. Enviar las preguntas abiertas a G3 y G8.

## 2026-12-28: Go 1.26.12, Vite 8.1.7 y parches de Alpine

- **Rama:** `chore/go-1.26.12-vite-8.1.7`. **Base:** `origin/main` en `d3744fc`. **Responsable:** Daniel.
- **Motivo:** Go 1.26.12 corrige fallas de seguridad en `mime`, `mime/multipart` y `net/http`; Vite 8.1.7 corrige GHSA-p4f5-76q4-ffq7 (CRITICAL). Son las mismas versiones que pyd-eventos (commit `5c61f73`), con el mismo `pnpm-lock.yaml`.
- **Qué cambió:** toolchain de Go, `go-version` del CI (2 jobs), imagen `golang` de build de los 3 Dockerfiles (ahora `alpine3.24`), Vite en el catalog y el lockfile, `docs/versiones.md`, la copia del DAS con versiones actualizadas y la guía de herramientas de Windows.
- **Imagen migrate:** `RUN apk upgrade --no-cache` reemplaza a los 5 paquetes con versión fija. Alpine v3.23 ya publica `busybox` 1.37.0-r34 y retiró la r31, así que el build con la versión fija no puede instalarla. A cambio, los paquetes dependen del día en que se construye la imagen; Trivy los revisa en la CI.
- **Sin cambios:** código de la API y del frontend, contrato, migraciones, imágenes finales (distroless y `alpine:3.23.7` con su digest) y umbrales del pipeline.

### Verificación (Windows, PowerShell 5.1)

| Comando                                                      | Resultado                                                                                             |
| :----------------------------------------------------------- | :---------------------------------------------------------------------------------------------------- |
| SHA-256 de `go1.26.12.windows-amd64.zip`                     | Igual al publicado en go.dev                                                                          |
| Digest de `golang:1.26.12-alpine3.24` en Docker Hub          | Igual al de los Dockerfiles                                                                           |
| `pnpm install --frozen-lockfile`                             | exit 0                                                                                                |
| `pnpm audit --audit-level high`                              | exit 0, sin vulnerabilidades conocidas                                                                |
| hadolint v2.15.1 `--failure-threshold error` (3 Dockerfiles) | exit 0; `Dockerfile.migrate` sin avisos, y un aviso informativo (DL3066) en cada uno de los otros dos |
| `actionlint .github/workflows/ci.yml`                        | exit 0                                                                                                |
| `pnpm verify`                                                | exit 0                                                                                                |
| Build de las imágenes, Trivy y e2e de la API                 | No ejecutados en local (Docker Desktop apagado; el e2e exige Linux y PostgreSQL). Los confirma la CI  |

### Siguiente paso

1. Daniel hace commit, push y el PR, y revisa en la CI el build y el Trivy de la imagen migrate.
2. `feat/contrato-compras` sale de esta rama.

## 2026-12-28: plan del contrato de compras (PR 1)

- **Rama:** `feat/contrato-compras`, sobre `chore/go-1.26.12-vite-8.1.7` (`37f6427`). Ese PR se mergea primero.
- **Estado:** plan aprobado por Daniel, con los ajustes de "Decisiones aprobadas". El resultado está en la entrada del 29/12.
- **Objetivo:** proveedores y compras con datos en memoria. Cubre RF-COM-01, 02, 03 y 06. Sigue la forma de trabajar de `feat/contrato-eventos` en pyd-eventos (su PR #26).

### Operaciones y permisos

| Operación              | Ruta                          | Permiso (`x-permiso`) | Éxito | Otros errores |
| :--------------------- | :---------------------------- | :-------------------- | :---- | :------------ |
| `listar-proveedores`   | `GET /api/proveedores`        | `compras:consultar`   | 200   |               |
| `crear-proveedor`      | `POST /api/proveedores`       | `compras:administrar` | 201   | 422           |
| `obtener-proveedor`    | `GET /api/proveedores/{id}`   | `compras:consultar`   | 200   | 404, 422      |
| `actualizar-proveedor` | `PATCH /api/proveedores/{id}` | `compras:administrar` | 200   | 404, 422      |
| `listar-compras`       | `GET /api/compras`            | `compras:consultar`   | 200   | 422           |
| `registrar-compra`     | `POST /api/compras`           | `compras:operar`      | 201   | 422           |
| `obtener-compra`       | `GET /api/compras/{id}`       | `compras:consultar`   | 200   | 404, 422      |

Todas responden además 401 y 403, siempre en RFC 9457. Un permiso no incluye a otro: quien registra compras también necesita `compras:consultar` para elegir al proveedor.

### Datos

- **Proveedor:** `id`, `nombre`, `tipo` (`fijo` u `ocasional`), `creado_en`, `actualizado_en`.
- **Compra, lo que se envía:** `fecha`, `proveedor_id`, `medio_pago` (`transferencia`, `efectivo`, `debito`, `credito`), `tipo_documento` (`factura`, `boleta`) y `lineas` con `producto_id`, `cantidad` y `valor_unitario`.
- **Compra, lo que agrega el servicio:** `id`, `numero` (correlativo, el `C-0001` del prototipo), el nombre del proveedor, `unidades`, `total`, `iva`, `costo_total` y, por línea, `costo_unitario` y `total`.
- **Listado:** resumen de cada compra, sin líneas, de la más reciente a la más antigua. Filtros opcionales que se combinan: `desde`, `hasta`, `proveedor_id` y `producto_id`.

### Reglas

1. Una compra tiene entre 1 y 200 líneas (RF-COM-02).
2. `cantidad` y `valor_unitario` son enteros mayores que 0. Máximos: 100.000 unidades y $100.000.000 por unidad, para que ningún total pierda precisión.
3. Con factura, `valor_unitario` viene con IVA y `costo_unitario` es el neto: `valor_unitario / 1,19`, redondeado al peso más cercano. Con boleta, `costo_unitario` es igual a `valor_unitario` (RF-COM-03: 11.900 queda en 10.000 con factura y en 11.900 con boleta).
4. El cálculo usa solo enteros, sin decimales flotantes. Con 19 % nunca se cae justo en medio peso, así que no hay empates que resolver.
5. Totales con factura: `costo_total` es el total con IVA dividido por 1,19 y redondeado una sola vez, e `iva` es la diferencia. Así `costo_total + iva` siempre da el total. Puede diferir en pesos de sumar los costos unitarios: 3 unidades de $1.000 dan un neto de $2.521, y 3 × $840 son $2.520. Con boleta, `iva` es 0.
6. El cliente no puede enviar los montos calculados: un campo desconocido responde 422.
7. El proveedor debe existir; si no, 422 en `body.proveedor_id`. Se revisa dentro del candado del store.
8. `producto_id` es texto opaco: de 1 a 100 caracteres sin espacios, se guarda tal como llega y no se comprueba en G3.
9. El nombre del proveedor no puede quedar en blanco, pero se puede repetir. `desde` no puede ser posterior a `hasta`.

### Archivos

| Archivo                                                  | Contenido                                                  |
| :------------------------------------------------------- | :--------------------------------------------------------- |
| `apps/api/internal/api/autorizacion.go`, `auth.go`       | `x-permiso` por operación y lectura del claim `permisos`   |
| `apps/api/internal/api/proveedores.go`, `compras.go`     | Un archivo por recurso: tipos del contrato y manejadores   |
| `apps/api/internal/api/conversiones.go`, `salud.go`      | Errores de dominio a RFC 9457 y registro de rutas          |
| `apps/api/internal/service/`                             | `reglas.go`, `iva.go`, `proveedores.go`, `compras.go`      |
| `apps/api/internal/store/store.go`, `memoria.go`         | Interfaz `Store` y versión en memoria                      |
| `apps/api/cmd/api/main.go`, `cmd/openapi/main.go`        | Conectan el service y el store                             |
| `apps/api/e2e/`                                          | Pruebas nuevas y sus golden en `testdata/`                 |
| `scripts/tareas.mjs`                                     | Suma las pruebas nuevas a la lista de e2e obligatorias     |
| `contracts/openapi.yaml`, `apps/web/src/api/schema.d.ts` | Generados con `pnpm codegen`                               |
| `docs/decisiones.md`                                     | Nuevo: pendientes y preguntas a cada grupo (ver más abajo) |
| `docs/modos-de-falla.md`, `README.md`                    | Modos de falla de compras y estado del servicio            |

### Pruebas

- **Unitarias:** IVA y redondeo (`iva_test.go`), reglas de compras y proveedores, filtros y autorización.
- **e2e contra el binario real, con golden:** `TestProveedoresReal`, `TestComprasReal`, `TestAccesoReal` (401 y 403 en las 7 operaciones) y `TestPeticionesSimultaneasReal` (20 compras a la vez: ninguna se pierde ni repite número).
- **Cobertura:** al menos 80 % del código nuevo. El e2e exige Linux y PostgreSQL, así que en Windows queda como no ejecutado y lo confirma la CI.

### Commits previstos

1. `docs:` este plan.
2. `feat:` autorización por operación con `x-permiso`.
3. `feat:` proveedores, con sus pruebas.
4. `feat:` compras con cálculo de IVA, con sus pruebas.
5. `test:` acceso por operación y peticiones simultáneas.
6. `docs:` decisiones, modos de falla y resultados.

### Fuera de este PR

- **Siguiente (PR 2):** PostgreSQL con Goose y sqlc.
- **Después:** importación masiva (RF-IMP-01), que debe informar qué filas se cargaron y cuáles tienen errores.
- **Dependen de otros grupos:** subir el stock en G8 (RF-COM-05), actualizar el costo en G3 y crear el producto desde la compra (RF-COM-04).
- **Sin protección todavía:** si se envía dos veces la misma compra, quedan dos compras. Va como pendiente en `docs/decisiones.md`.
- Editar o anular compras, y las pantallas.

### Decisiones aprobadas

1. **Precio de venta:** no se guarda en la compra. Es un dato de Productos (`precio_venta` en G3) y el prototipo lo pide solo al crear un producto.
2. **Medio de pago:** se incluye, porque RF-COM-02 lo exige.
3. **Valor con IVA:** en factura se digita el total con IVA, como en el prototipo. En los requisitos sigue pendiente de confirmar con el cliente (PV15).
4. **Productos exentos:** toda factura se trata como afecta a IVA. G3 distingue `IVA` y `EXENTO`, así que queda como pregunta.
5. **Proveedores:** el nombre se puede repetir. No se guarda RUT, porque RF-COM-01 pide solo nombre y tipo.

### Qué irá en `docs/decisiones.md`

- **Costo en G3:** cómo se actualizará. Su `costo_unitario` se define con IVA incluido y nosotros guardamos el neto cuando hay factura.
- **Autenticación de G3:** su contrato no la declara. Hay que preguntar si exigirá sesión.
- **Stock en G8:** cómo se registrará la entrada, con `Idempotency-Key` y el permiso `stock:operar`.
- **Clave por usuario en G8:** la misma clave devuelve el mismo movimiento solo si coinciden el usuario y el contenido. Si otra persona reintenta la entrada, recibiría 409. Hay que preguntar cómo manejarlo.
- **`producto_id` en G8:** exige un UUID y nosotros lo guardamos como texto opaco. Hay que confirmar que el `id` de G3 es el que espera G8.
- **Permisos en G6:** si sus roles incluirán `compras:consultar`, `compras:operar` y `compras:administrar`.
- **Doble envío:** cómo evitar que la misma compra se registre dos veces.

## 2026-12-29: contrato de proveedores y compras (PR 1)

- **Rama:** `feat/contrato-compras`, sobre `chore/go-1.26.12-vite-8.1.7` (`37f6427`). **Responsable:** Daniel.
- **Qué cambió:** las 7 operaciones del plan, con permiso por operación (`x-permiso`), capas Handler → Service → Store y datos en memoria. El IVA se calcula en `internal/service/iva.go`.
- **Documentos:** `docs/decisiones.md` (nuevo) reúne decisiones, pendientes y preguntas a G3, G8, G6 y el cliente. `docs/modos-de-falla.md` suma los de proveedores y compras.
- **Para el PR 2:** implementar `store.Store` con PostgreSQL. La función `cambiar` debe correr dentro de la transacción, con la fila bloqueada (`SELECT … FOR UPDATE`). El número de compra no se puede sacar contando filas, como en memoria: dos transacciones simultáneas obtendrían el mismo.
- **Sin cambios:** tablas, pantallas (salvo los tipos generados), versiones, CI y umbrales.

### Verificación (Windows, PowerShell 5.1)

| Comprobación                                                                     | Resultado                                                                                                                                            |
| :------------------------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------------- |
| Partes de `pnpm verify`, corridas en paralelo                                    | exit 0 en todas                                                                                                                                      |
| Pruebas unitarias del service                                                    | Aprobadas; 99,1 % de cobertura entre service y store                                                                                                 |
| e2e de proveedores, compras, acceso, simultaneidad y fechas, con el binario real | Aprobados tres veces seguidas. No usan la base de datos; en Windows se corrieron cambiando solo la forma de cerrar el proceso, fuera del repositorio |
| `TestContratoDelBinario`                                                         | Aprobado: el contrato generado es el versionado                                                                                                      |
| 8 protecciones rotas a propósito                                                 | Las pruebas detectaron todas (ver `docs/modos-de-falla.md`)                                                                                          |
| `pnpm test:e2e:api` completo y cobertura de código nuevo                         | No ejecutados: exigen Linux y PostgreSQL. Los confirma la CI                                                                                         |

### Siguiente paso

1. Mergear primero el PR de versiones y después este.
2. Enviar las preguntas de `docs/decisiones.md` a cada grupo.
3. PR 2: proveedores y compras en PostgreSQL, con Goose y sqlc.
4. Después: importación masiva (RF-IMP-01).

## 2026-12-31: plan de ajustes al contrato y la lógica de compras

- **Rama:** `feat/compras-ajustes`, desde `main` (`654b8a1`, que ya trae el PR #27).
- **Estado:** plan aprobado por Daniel el 31-12.
- **Objetivo:** ajustar el contrato y las reglas antes de crear las tablas, con lo que confirmó el cliente el 22-10 y lo que decidió el equipo el 31-12 (`docs/decisiones.md`). Los datos siguen en memoria.

### Operaciones

| Operación                                 | Ruta                               | Permiso (`x-permiso`) | Cambio                                |
| :---------------------------------------- | :--------------------------------- | :-------------------- | :------------------------------------ |
| `crear-proveedor`, `actualizar-proveedor` | Las de hoy                         | `compras:administrar` | Suman 409 si el RUT ya existe         |
| `registrar-compra`                        | `POST /api/compras`                | `compras:operar`      | Campos nuevos                         |
| `corregir-compra`                         | `PATCH /api/compras/{id}`          | `compras:operar`      | Nueva: 200, 404, 409 y 422            |
| `anular-compra`                           | `POST /api/compras/{id}/anulacion` | `compras:operar`      | Nueva: 200, 404, 409 y 422            |
| `listar-compras`, `obtener-compra`        | Las de hoy                         | `compras:consultar`   | Muestran el estado y los datos nuevos |

### Campos nuevos

| Recurso   | Campo              | Regla                                                                                      |
| :-------- | :----------------- | :----------------------------------------------------------------------------------------- |
| Proveedor | `rut`, `direccion` | Opcionales                                                                                 |
| Compra    | `ubicacion`        | Opcional: `bodega`, `tienda` o `tienda_movil`. Si no viene, la compra queda sin ubicación  |
| Compra    | `numero_documento` | Opcional. Es el número de la factura o boleta, distinto de `numero`, que es el correlativo |
| Compra    | `estado`           | Lo pone el servicio: `vigente` o `anulada`                                                 |
| Compra    | `cambios`          | Solo en el detalle: correcciones y anulación, con autor, fecha y valores                   |
| Línea     | `descuento`        | Opcional, porcentaje entero de 0 a 100. Si no se envía, es 0                               |
| Línea     | `afecto_iva`       | Opcional. Si no se envía, es verdadero                                                     |
| Listado   | `totales`          | Unidades, total, IVA y costo de las compras vigentes que cumplen los filtros               |

### Reglas del proveedor

1. El RUT se acepta con o sin puntos y se guarda sin puntos, con guion y K mayúscula (`11111111-1`). Así el mismo RUT escrito de dos formas cuenta como repetido.
2. Un RUT con formato o dígito verificador incorrecto responde 422 en `body.rut`; uno repetido, 409. Varios proveedores pueden no tener RUT.
3. La unicidad se revisa dentro del candado del store: de dos altas simultáneas con el mismo RUT, solo una se guarda.
4. En el PATCH, enviar `rut` o `direccion` vacíos borra el dato.
5. El nombre que muestran las compras ya es el actual, y `TestCompraMuestraElNombreActualDelProveedor` ya lo comprueba. No cambia.

### Cálculo

1. **Total de la línea:** cantidad × precio unitario, menos el descuento.
2. **Costo unitario:** el precio con descuento; si es factura y la línea es afecta, sin IVA.
3. **Totales de la compra:** `costo_total` es el neto de la suma de las líneas afectas más la suma de las exentas. `iva` es la diferencia con el total. Con boleta el costo es el total y el IVA es 0.
4. Cada monto se redondea una sola vez, al peso más cercano, desde el valor exacto. Se calcula solo con enteros.

| Ejemplo                                    |  Total | Costo unitario | Costo total |   IVA |
| :----------------------------------------- | -----: | -------------: | ----------: | ----: |
| Factura, 2 × $11.900                       | 23.800 |         10.000 |      20.000 | 3.800 |
| Factura, 2 × $11.900 con 10 % de descuento | 21.420 |          9.000 |      18.000 | 3.420 |
| Factura, 2 × $11.900 exenta                | 23.800 |         11.900 |      23.800 |     0 |
| Boleta, 2 × $11.900 con 10 % de descuento  | 21.420 |         10.710 |      21.420 |     0 |

### Corregir y anular

1. Corregir cambia solo los campos enviados. Si viene `lineas`, reemplaza la lista completa. Se aplican las reglas del registro y se recalculan los montos; `id`, `numero` y `creado_en` no cambian.
2. Cada corrección y anulación guarda el usuario (`sub` del JWT), la fecha y hora, y el valor anterior y el nuevo de cada campo. Se guarda junto con la compra, dentro del mismo candado.
3. Si una corrección no cambia nada, responde 200 y no deja registro.
4. Una compra anulada no se puede corregir ni volver a anular: 409.
5. Una compra anulada sigue en el listado y en el detalle, con su estado y sus montos, pero no suma en `totales`.
6. Si el token no trae `sub`, responde 401: no hay cambios sin autor. Sin autenticación (solo dev y test) el autor queda como `sin-sesion`.

### Compatibilidad del contrato

La CI compara el contrato con el de `main` y falla ante un cambio incompatible (`pnpm check:contract`). Se midió con la misma versión de oasdiff (v1.35.0), sobre copias del contrato:

| Cambio                                                   | Resultado                              |
| :------------------------------------------------------- | :------------------------------------- |
| `ubicacion` obligatoria en `POST /api/compras`           | Falla: `new-required-request-property` |
| `ubicacion` opcional                                     | Pasa                                   |
| RUT, dirección, descuento, `afecto_iva`, número y estado | Pasa                                   |

**Decisión:** la ubicación es opcional en el contrato y también en el servicio, para que el contrato diga la verdad. El formulario la pedirá siempre. Será obligatoria al integrar el stock con G8, con `/api/v2` si oasdiff lo exige.

El medio de pago no cambia: ya tiene los cuatro valores que confirmó el cliente (`efectivo`, `transferencia`, `debito` y `credito`).

### Pruebas

- **Unitarias del service:** RUT válido, inválido y repetido; descuento; línea exenta con factura; corregir; anular; no se corrige una anulada.
- **`TestAccesoReal`:** 401 y 403 en las 9 operaciones.
- **e2e con golden:** proveedores y compras ampliados, con correcciones, anulación y totales.
- **Simultáneas:** 20 altas con el mismo RUT dan un 201 y 19 respuestas 409; 20 anulaciones de la misma compra dan un 200 y 19 respuestas 409.
- **Modos de falla:** los nuevos van al final de `docs/modos-de-falla.md`, con las protecciones rotas a propósito.
- **Cobertura:** al menos 80 % del código nuevo, que confirma la CI. El contrato se genera con `pnpm codegen`.

### Commits previstos

1. `docs:` este plan y las decisiones.
2. `feat:` RUT y dirección del proveedor.
3. `feat:` ubicación, número de documento, descuento y líneas exentas.
4. `feat:` corregir y anular compras, con su registro de cambios.
5. `docs:` modos de falla y resultados.

### Fuera de este PR

- PostgreSQL, importación masiva y pantallas.
- Llamadas a G3 y G8, y el cálculo del costo promedio y FIFO.
- Bitácora de quién crea cada registro y de los cambios en proveedores (RF-USR-04), y su consulta por fecha o usuario (RF-USR-05).
- La copia del contrato de G3, que va en su propio PR.

### Resultados

- **Hecho:** los pasos 1 a 4 de "Commits previstos", con 9 operaciones en el contrato. Los modos de falla están en `docs/modos-de-falla.md` y las limitaciones, en `docs/decisiones.md`.
- **Simultáneas:** de 20 altas con el mismo RUT se crea 1 y 19 reciben 409; de 20 anulaciones se acepta 1 y 19 reciben 409; 20 correcciones quedan registradas, cada una a partir de la anterior.
- **Protecciones rotas a propósito:** 16, todas detectadas.

### Verificación (Windows, PowerShell 5.1)

| Comprobación                                                                                  | Resultado                                              |
| --------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| `pnpm codegen`, formato, lint, tipos, build, `verify-go` y `pnpm test`                        | exit 0                                                 |
| oasdiff v1.35.0 contra el contrato de `main`                                                  | Sin cambios incompatibles                              |
| e2e de acceso, proveedores, compras, correcciones, fechas y simultáneas, con el binario local | Aprobados, 3 veces                                     |
| Cobertura de `internal/service`                                                               | 99,3 %                                                 |
| Gitleaks en `apps/api`, `contracts` y `scripts`                                               | Sin hallazgos                                          |
| `pnpm test:e2e:api` con PostgreSQL                                                            | No ejecutado en local (exige Linux). Lo confirma la CI |
| Cobertura de código nuevo                                                                     | No medida en local. La confirma la CI                  |

### Siguiente paso

1. Mergear primero el PR de js-yaml 4.3.3 (GHSA-2xrw-5p2q-h55j): sin él, `pnpm audit` falla en la CI de cualquier rama.
2. Traer `main` a esta rama, subirla y abrir su PR.
3. PostgreSQL, en un PR posterior.
