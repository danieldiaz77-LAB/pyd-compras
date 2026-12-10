# Contratos externos

Esta carpeta guarda **copias fijas** de los contratos OpenAPI de los grupos de los que depende pyd-compras. Programamos contra ellas con mocks de MSW (`apps/web/src/mocks/`) mientras esos servicios no estén disponibles.

Reglas:

- **No se editan a mano.** Cada archivo es idéntico, byte a byte, al del commit indicado en la tabla. El SHA-256 lo comprueba.
- `.prettierignore` excluye esta carpeta para que nadie los reformatee; si prettier los tocara, el SHA-256 dejaría de coincidir.
- No son nuestro contrato. El nuestro es `contracts/openapi.yaml`, que se genera desde el código Go con `pnpm codegen`.

## Contratos fijados

| Grupo | Repo                                                                                                          | Commit fijado                              | SHA-256                                                            | Archivo                        | Qué usamos                                                                                                                                                                                                                       |
| :---- | :------------------------------------------------------------------------------------------------------------ | :----------------------------------------- | :----------------------------------------------------------------- | :----------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| G3    | [PINGESO-EJECU/ejecu-productos](https://github.com/PINGESO-EJECU/ejecu-productos)                             | `faf464270f62b4a919e82abbcb557690f4993e1c` | `6ba8293a86e094ecb088871e11bdda42548e9e7effc9bbdccc47d30f90735384` | `g3-productos.openapi.yaml`    | Productos: `GET /api/productos` (filtros `categoria_id`, `departamento_id`, `permite_venta`) y `GET /api/productos/{id}`. Del `Producto`: `id`, `sku`, `nombre` y `precio_venta` (pesos, entero, IVA incluido; puede ser `null`) |
| G8    | [PINGESO-EJECU/stock_pingeso](https://github.com/PINGESO-EJECU/stock_pingeso)                                 | `c47183deef1017691445ea53ba39bacf1b2bb824` | `2556fbc20c3c9c388be83d35d9fef99eb81a00c66ad80c9f2e1e70554e0c1d77` | `g8-stock.openapi.yaml`        | Cantidad: `GET /api/v1/existencias/{producto_id}` (`cantidad`, `version`). Movimientos: `POST /api/v1/movimientos` con `tipo` `entrada`, `salida` o `ajuste`, y `GET /api/v1/movimientos` para el historial                      |
| G6    | [PINGESO-EJECU/ejecu-microservicio-BT-grupo6](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6) | `1685b345d47a889b722c403e706ac7f48a21f081` | `bd7040dd29be70a5f3154a4b754671172fb8cc4c3a2a612572f57688b8644940` | `g6-base-tecnica.openapi.yaml` | Login: `POST /api/sesiones`, `GET /api/sesiones/actual` y `DELETE /api/sesiones` (cookie `sesion`). JWKS: `GET /.well-known/jwks.json`. Usuarios: `/api/usuarios` y `/api/usuarios/{id}`. Roles: `GET /api/roles`                |

Cada archivo se descargó desde `https://raw.githubusercontent.com/<repo>/<commit>/contracts/openapi.yaml`.

### Detalles que hay que respetar en los mocks

- **G3:** el `sku` lo genera Productos, es inmutable y sigue el patrón `^[A-Z0-9][A-Z0-9_-]{2,63}$` (ejemplo `BEB-000001`; el prefijo es el `codigo` del departamento). `precio_venta` es `null` cuando el producto no tiene precio.
- **G8:**
  - `POST /api/v1/movimientos` exige el header `Idempotency-Key` (8 a 128 caracteres, `^[A-Za-z0-9._:-]+$`). Repetir la misma clave con el mismo contenido devuelve el mismo movimiento (201); la misma clave con otro contenido devuelve 409.
  - En un `ajuste`, `cantidad` es el nuevo saldo absoluto y `version_esperada` es obligatoria; si no coincide, la respuesta es 409.
  - Permisos: `stock:consultar` para leer, `stock:operar` para entrada y salida, y `stock:administrar` para ajuste.
- **G6:** la sesión viaja en la cookie `sesion` (JWT). Cada ruta de usuarios y roles indica el permiso que exige (`usuarios:leer`, `usuarios:crear`, `usuarios:editar`, `roles:leer`).

## Cómo actualizar un contrato

Siempre en un PR propio, uno por grupo:

1. Descargar el archivo desde el nuevo commit, sin editarlo:

   ```powershell
   curl.exe -sSfL -o contracts/externos/<archivo> https://raw.githubusercontent.com/<repo>/<commit nuevo>/contracts/openapi.yaml
   ```

2. Calcular el hash con `Get-FileHash -Algorithm SHA256 contracts/externos/<archivo>` y compararlo con el que confirme el grupo dueño.
3. Actualizar el commit y el SHA-256 en la tabla.
4. Revisar con `git diff` qué cambió en el contrato y ajustar los mocks de MSW y el código que lo usa.
5. Anotar el cambio en `docs/continuidad.md`.

## Preguntas abiertas

| Para | Pregunta                                                                                                                                            |
| :--- | :-------------------------------------------------------------------------------------------------------------------------------------------------- |
| G3   | ¿El formato del SKU queda fijo como `BEB-000001` (código del departamento, guion y 6 dígitos)? El contrato solo exige `^[A-Z0-9][A-Z0-9_-]{2,63}$`. |
| G3   | El contrato no declara autenticación (`securitySchemes`). ¿Las rutas de productos van a exigir la cookie `sesion` o un JWT, como G6 y G8?           |
| G8   | ¿Habrá ubicaciones y traslados? Hoy `tipo` solo admite `entrada`, `salida` y `ajuste`, y no hay campo de ubicación.                                 |
| G8   | `Idempotency-Key` ya es obligatorio en `POST /api/v1/movimientos`. ¿Cuánto tiempo se guarda una clave? ¿Una clave sirve para siempre o vence?       |
