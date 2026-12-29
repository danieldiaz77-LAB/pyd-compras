# Decisiones y pendientes: pyd-compras

Qué se decidió, qué falta decidir y qué hay que preguntar a otros grupos. Lo que dice de G3, G8 y G6 sale de las copias fijas de [contracts/externos](../contracts/externos/README.md); lo que no está ahí queda como pregunta.

## Decisiones tomadas (28-12-2026)

| Tema                 | Decisión                                                                                               | Motivo                                                                                        |
| :------------------- | :----------------------------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------- |
| Costo de cada compra | Con factura se ingresa el valor con IVA y se guarda el neto; con boleta queda bruto                    | RF-COM-03                                                                                     |
| Redondeo             | Al peso más cercano, solo con enteros. El costo total se redondea una vez, sobre el total de la compra | Costo e IVA siempre suman el total. Puede diferir en unos pesos de sumar los costos unitarios |
| Medio de pago        | Se guarda en la compra                                                                                 | RF-COM-02                                                                                     |
| Precio de venta      | No se guarda en la compra                                                                              | Es un dato de Productos (`precio_venta` en G3)                                                |
| Proveedores          | Nombre y tipo. El nombre se puede repetir y no se guarda RUT                                           | RF-COM-01 pide solo esos datos                                                                |
| `producto_id`        | Texto opaco, tal como llega. No se arma ni se corta el SKU, ni se comprueba en G3                      | El producto pertenece a G3                                                                    |
| Número de compra     | Correlativo desde 1, lo asigna el servicio                                                             | El prototipo identifica las compras así (`C-0001`)                                            |
| Permisos             | `compras:consultar`, `compras:operar` y `compras:administrar`. Uno no incluye a otro                   | Mismo criterio que pyd-eventos                                                                |

## Pendientes

### 1. Actualizar el costo en G3

- **Qué hay:** `PATCH /api/productos/{id}` acepta `costo_unitario`, definido como "IVA incluido".
- **Problema:** con factura guardamos el neto. Enviarlo en ese campo cambiaría su significado.
- **Además:** si un producto se compró a distintos costos, falta saber cuál usar: el último, un promedio u otro. Es la pregunta PV11 al cliente, sin respuesta.
- **Estado:** no se envía nada a G3 hasta tener las dos respuestas.

### 2. Sumar el stock en G8 (RF-COM-05)

- **Qué hay:** `POST /api/v1/movimientos` con `tipo: entrada`. Pide el permiso `stock:operar` y el header `Idempotency-Key` (8 a 128 caracteres, `^[A-Za-z0-9._:-]+$`). `motivo` es obligatorio (3 a 500 caracteres) y `referencia` es opcional (hasta 200).
- **Propuesta:** un movimiento por línea, con una clave que siempre sea la misma para esa línea, por ejemplo `compra-<id de la compra>-<número de línea>`, y el id de la compra en `referencia`. Así un reintento no suma dos veces.
- **Clave por usuario:** G8 devuelve el mismo movimiento solo si se repiten la clave, el usuario y el contenido; si no, responde 409. Si otra persona reintenta la entrada, recibiría 409 aunque el movimiento sea el mismo.
- **`producto_id` UUID:** G8 exige un UUID y aquí es texto opaco. Una compra con otro formato se guardaría, pero su entrada fallaría en G8.
- **Ubicación:** RF-COM-05 pide sumar en la ubicación de ingreso y el contrato de G8 no tiene ese campo. En qué ubicación ingresan las compras es la pregunta PV5 al cliente.
- **Falta decidir:** qué hacer si la compra se guarda y G8 no responde.

### 3. Doble envío de una compra

Si se envía dos veces la misma compra, quedan dos compras con números distintos. No hay protección en este PR.

**Propuesta:** exigir `Idempotency-Key` también en `POST /api/compras`, guardada en la misma transacción que la compra. Conviene resolverlo antes de conectar G8, porque una compra repetida duplicaría también el stock.

### 4. Nombre del proveedor en el historial

El historial muestra el nombre actual: si se renombra un proveedor, cambia también en sus compras antiguas. Hay que confirmarlo antes de crear las tablas del PR 2.

### 5. Crear un producto desde la compra (RF-COM-04)

La compra recibe un `producto_id` que ya existe. La pantalla puede crear antes el producto en G3 (`POST /api/productos`) y usar el `id` que devuelve. Depende de las respuestas de G3 sobre costo y sesión.

### 6. Importación masiva (RF-IMP-01)

Fuera de este PR. Debe cargar las filas correctas e informar cuáles tienen errores, sin cargar esas.

## Preguntas

| Para    | Pregunta                                                                                                                               |
| :------ | :------------------------------------------------------------------------------------------------------------------------------------- |
| G3      | `costo_unitario` se define con IVA incluido. ¿Cómo enviamos el costo de una compra con factura, que para nosotros es neto?             |
| G3      | El contrato no declara autenticación. ¿Las rutas de productos van a exigir la sesión de G6? ¿Con qué permiso se edita el costo?        |
| G3      | ¿El `id` del producto es el mismo que G8 espera en `producto_id`?                                                                      |
| G8      | La clave de idempotencia depende del usuario. ¿Cómo reintenta otra persona, o el propio servicio, una entrada que quedó pendiente?     |
| G8      | ¿Cuánto tiempo se guarda una clave?                                                                                                    |
| G8      | ¿Habrá ubicaciones? RF-COM-05 pide sumar el stock en la ubicación de ingreso.                                                          |
| G6      | ¿Sus roles incluirán `compras:consultar`, `compras:operar` y `compras:administrar`? Quien registra compras necesita los dos primeros.  |
| G6      | ¿El JWT lleva la lista en el claim `permisos`? Así lo leemos hoy; su contrato muestra ese campo en la sesión, pero no describe el JWT. |
| Cliente | PV15: en compras con factura, ¿se digita el neto o el total con IVA? Hoy se usa el total con IVA, como en el prototipo.                |
| Cliente | PV11: si un producto se compró a distintos costos, ¿cuál se usa para el margen?                                                        |
| Cliente | PV5: ¿en qué ubicación ingresan las compras?                                                                                           |
| Cliente | ¿Compran con facturas exentas de IVA? Hoy toda factura se trata como afecta, aunque G3 distingue productos `IVA` y `EXENTO`.           |
