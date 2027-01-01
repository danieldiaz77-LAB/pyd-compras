# Decisiones y pendientes: pyd-compras

Qué se decidió, qué falta decidir y qué hay que preguntar a otros grupos. Lo que dice de G3, G8 y G6 sale de las copias fijas de [contracts/externos](../contracts/externos/README.md); lo que no está ahí queda como pregunta.

## Confirmado por el cliente (22-10)

| Tema                        | Qué confirmó                                                                            |
| :-------------------------- | :-------------------------------------------------------------------------------------- |
| Ubicaciones (PV5)           | Las compras ingresan a bodega, tienda o tienda móvil                                    |
| Proveedor                   | Pidió registrar RUT y dirección, además de nombre y tipo                                |
| IVA (PV15)                  | Con factura se ingresa el total con IVA y se guarda el costo neto; con boleta, el bruto |
| Medio de pago               | Efectivo, transferencia, débito y crédito. El contrato ya tiene los cuatro              |
| Costo para el margen (PV11) | Promedio para PYMEs y FIFO por lote para juegos de mesa                                 |

## Decidido por el equipo (31-12)

| Tema                                 | Decisión                                                                                                                                                                                                                                              |
| :----------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Bodega                               | Hay una sola                                                                                                                                                                                                                                          |
| Ubicación de ingreso                 | Se elige en cada compra. Es opcional en el contrato y en el servicio, y el formulario la pide siempre. Si no viene, la compra queda sin ubicación: no se inventa una. Será obligatoria al integrar el stock con G8, con `/api/v2` si oasdiff lo exige |
| RUT, dirección y número de documento | Opcionales. Si viene RUT, se valida y no se puede repetir                                                                                                                                                                                             |
| Nombre del proveedor                 | Las compras guardan `proveedor_id` y muestran el nombre actual: si cambia, se ve el nuevo también en las antiguas                                                                                                                                     |
| Valor de la línea                    | Se ingresan cantidad y precio unitario; el total lo calcula el sistema                                                                                                                                                                                |
| Corregir una compra                  | Sí, con `compras:operar`. Queda registrado quién la cambió, qué cambió y cuándo (RF-USR-04)                                                                                                                                                           |
| Anular una compra                    | Sí, con `compras:operar`. No se borra, no se puede corregir después y no cuenta en los totales                                                                                                                                                        |
| Exentas                              | Opcional: cada línea trae `afecto_iva`, verdadero si no se envía. Si es falso, no se descuenta IVA                                                                                                                                                    |
| Descuento de proveedor               | Opcional: porcentaje de 0 a 100 por línea, que se aplica antes de la regla de IVA                                                                                                                                                                     |

## Decisiones anteriores que siguen vigentes (28-12)

| Tema             | Decisión                                                                                        | Motivo                                                                                        |
| :--------------- | :---------------------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------- |
| Redondeo         | Al peso más cercano, solo con enteros. El neto se redondea una vez, sobre el total de la compra | Costo e IVA siempre suman el total. Puede diferir en unos pesos de sumar los costos unitarios |
| Precio de venta  | No se guarda en la compra                                                                       | Es un dato de Productos (`precio_venta` en G3)                                                |
| `producto_id`    | Texto opaco, tal como llega. No se arma ni se corta el SKU, ni se comprueba en G3               | El producto pertenece a G3                                                                    |
| Número de compra | Correlativo desde 1, lo asigna el servicio                                                      | El prototipo identifica las compras así (`C-0001`)                                            |
| Permisos         | `compras:consultar`, `compras:operar` y `compras:administrar`. Uno no incluye a otro            | Mismo criterio que pyd-eventos                                                                |

## Por confirmar con el cliente

| Tema       | Pregunta                                                                                            | Mientras tanto                |
| :--------- | :-------------------------------------------------------------------------------------------------- | :---------------------------- |
| Exentas    | ¿Compran productos exentos de IVA? ¿Una misma factura puede traer afectos y exentos?                | Se puede marcar cada línea    |
| Descuentos | ¿Los proveedores hacen descuentos por producto y en porcentaje? ¿También sobre el total o en pesos? | Porcentaje opcional por línea |
| RUT        | ¿Debe ser obligatorio?                                                                              | Opcional                      |

## Limitaciones conocidas

- **3 unidades por $10.000 no se pueden registrar exactas.** El precio unitario es entero: 3 × 3.333 son 9.999 y 3 × 3.334 son 10.002.
- **El descuento es un porcentaje entero.** Uno de 12,5 % no se puede ingresar.
- **La ubicación se puede cambiar, pero no volver a dejar vacía.** Una compra que ya tiene ubicación siempre conserva alguna.
- **El registro de cambios compara las líneas por posición.** Si se quita una línea del medio, las siguientes también aparecen como cambiadas. Los valores anteriores y nuevos son correctos.

## Pendientes

### 1. Costo para el margen, con G3 y G5

- **Qué guarda Compras:** el costo de cada línea, con su cantidad y la fecha de la compra. No calcula promedios ni lotes.
- **Qué pidió el cliente (22-10):** promedio para PYMEs y FIFO por lote para juegos de mesa. FIFO significa que se vende primero lo que se compró primero, con el costo de esa compra.
- **Falta decidir:** qué servicio hace ese cálculo y cómo se sabe qué método usa cada producto.
- **Costo en G3:** `PATCH /api/productos/{id}` acepta un solo `costo_unitario`, con IVA incluido, y exige `productos:administrar`. Un solo valor no alcanza para FIFO.
- **Estado:** no se envía nada a G3 hasta resolverlo.

### 2. Sumar el stock en G8 (RF-COM-05)

- **Qué hay:** `POST /api/v1/movimientos` con `tipo: entrada`. Pide el permiso `stock:operar` y el header `Idempotency-Key` (8 a 128 caracteres, `^[A-Za-z0-9._:-]+$`). `motivo` es obligatorio (3 a 500 caracteres) y `referencia` es opcional (hasta 200).
- **Propuesta:** un movimiento por línea, con una clave que siempre sea la misma para esa línea, por ejemplo `compra-<id de la compra>-<número de línea>`, y el id de la compra en `referencia`. Así un reintento no suma dos veces.
- **Clave por usuario:** G8 devuelve el mismo movimiento solo si se repiten la clave, el usuario y el contenido; si no, responde 409. Si otra persona reintenta la entrada, recibiría 409 aunque el movimiento sea el mismo.
- **`producto_id` UUID:** G8 exige un UUID y aquí es texto opaco. Una compra con otro formato se guardaría, pero su entrada fallaría en G8.
- **Ubicación:** el contrato de G8 no tiene ese campo. Al integrarlo, la ubicación pasa a ser obligatoria en la compra; falta decidir qué hacer con las compras que quedaron sin ubicación.
- **Correcciones y anulaciones:** si se corrige o anula una compra que ya sumó stock, G8 también debe corregirse. Falta decidir cómo.
- **Falta decidir:** qué hacer si la compra se guarda y G8 no responde.

### 3. Doble envío de una compra

Si se envía dos veces la misma compra, quedan dos compras con números distintos. Todavía no hay protección.

**Propuesta:** exigir `Idempotency-Key` también en `POST /api/compras`, guardada en la misma transacción que la compra. Conviene resolverlo antes de conectar G8, porque una compra repetida duplicaría también el stock.

### 4. Crear un producto desde la compra (RF-COM-04)

La compra recibe un `producto_id` que ya existe. La pantalla puede crear antes el producto en G3 (`POST /api/productos`) y usar el `id` que devuelve. Depende de las respuestas de G3 sobre costo y sesión.

### 5. Importación masiva (RF-IMP-01)

Va en un PR posterior. Debe cargar las filas correctas e informar cuáles tienen errores, sin cargar esas.

## Preguntas

| Para    | Pregunta                                                                                                                                               |
| :------ | :----------------------------------------------------------------------------------------------------------------------------------------------------- |
| G3 y G5 | El cliente pidió costo promedio para PYMEs y FIFO por lote para juegos de mesa. ¿Qué servicio lo calcula y qué datos necesita de Compras?              |
| G3      | ¿Cómo se reconoce si un producto es de una PYME o un juego de mesa?                                                                                    |
| G8      | La clave de idempotencia depende del usuario. ¿Cómo reintenta otra persona, o el propio servicio, una entrada que quedó pendiente?                     |
| G8      | ¿Cuánto tiempo se guarda una clave?                                                                                                                    |
| G8      | ¿Tendrán las ubicaciones bodega, tienda y tienda móvil? ¿Con qué valores se envían en una entrada?                                                     |
| G6      | ¿Sus roles incluirán `compras:consultar`, `compras:operar` y `compras:administrar`? Quien registra compras necesita los dos primeros.                  |
| G6      | ¿El JWT lleva la lista en el claim `permisos` y el `id` del usuario en `sub`? Su contrato muestra los dos datos en la sesión, pero no describe el JWT. |
| G6      | ¿Habrá una bitácora común (RF-USR-04 y 05) o cada servicio guarda la suya?                                                                             |
| Cliente | ¿La tienda móvil es la camioneta que mencionan los requisitos?                                                                                         |
| Cliente | ¿Cómo se registra el despacho que cobra un proveedor?                                                                                                  |

## Preguntas resueltas

| Para    | Pregunta                                                  | Respuesta                                                                                                                            |
| :------ | :-------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------- |
| G3      | ¿`costo_unitario` lleva IVA?                              | Sí, siempre. Se le enviaría el valor con IVA, no nuestro neto                                                                        |
| G3      | ¿Las rutas de productos exigen sesión?                    | Leer es público. Crear, editar y borrar exige `productos:administrar`. Está en su contrato desde el 19-12; nuestra copia es anterior |
| G3      | ¿El `id` del producto es el que espera G8?                | Sí, los dos usan UUID                                                                                                                |
| Cliente | PV15: con factura, ¿se digita el neto o el total con IVA? | El total con IVA                                                                                                                     |
