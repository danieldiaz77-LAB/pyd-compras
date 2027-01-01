# Corregir y anular compras por HTTP

## Corregir

- sin cambios: 200 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 3 u · total 13900 = costo 11681 + IVA 2219 · [producto-A: 1 × 11900 = 11900, costo 10000] · [11111111-1111-4111-8111-111111111111: 2 × 1000 = 2000, costo 840]
- sin registro de cambios
- con los mismos valores: 200 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 3 u · total 13900 = costo 11681 + IVA 2219 · [producto-A: 1 × 11900 = 11900, costo 10000] · [11111111-1111-4111-8111-111111111111: 2 × 1000 = 2000, costo 840]
- sin registro de cambios
- agregar número y ubicación: 200 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 3 u · total 13900 = costo 11681 + IVA 2219 · documento "F-1234" · en "bodega" · [producto-A: 1 × 11900 = 11900, costo 10000] · [11111111-1111-4111-8111-111111111111: 2 × 1000 = 2000, costo 840]
- cambio 1: correccion de ana · numero_documento: — → "F-1234" · ubicacion: — → "bodega"
- otra persona cambia fecha, pago y proveedor: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · factura · debito · 3 u · total 13900 = costo 11681 + IVA 2219 · documento "F-1234" · en "bodega" · [producto-A: 1 × 11900 = 11900, costo 10000] · [11111111-1111-4111-8111-111111111111: 2 × 1000 = 2000, costo 840]
- cambio 2: correccion de beto · fecha: "2027-01-15" → "2027-01-20" · proveedor_id: "id de Editorial" → "id de Bodega" · medio_pago: "transferencia" → "debito"
- cambiar cantidad y descuento de una línea: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · factura · debito · 4 u · total 23420 = costo 19681 + IVA 3739 · documento "F-1234" · en "bodega" · [producto-A: 2 × 11900 - 10 % = 21420, costo 9000] · [11111111-1111-4111-8111-111111111111: 2 × 1000 = 2000, costo 840]
- cambio 3: correccion de ana · lineas[0].cantidad: "1" → "2" · lineas[0].descuento: "0" → "10"
- quitar una línea: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · factura · debito · 2 u · total 21420 = costo 18000 + IVA 3420 · documento "F-1234" · en "bodega" · [producto-A: 2 × 11900 - 10 % = 21420, costo 9000]
- cambio 4: correccion de ana · lineas[1].producto_id: "11111111-1111-4111-8111-111111111111" → — · lineas[1].cantidad: "2" → — · lineas[1].valor_unitario: "1000" → — · lineas[1].descuento: "0" → — · lineas[1].afecto_iva: "true" → —
- pasar a boleta recalcula el costo: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · boleta · debito · 2 u · total 21420 = costo 21420 + IVA 0 · documento "F-1234" · en "bodega" · [producto-A: 2 × 11900 - 10 % = 21420, costo 10710]
- cambio 5: correccion de ana · tipo_documento: "factura" → "boleta"
- borrar el número: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · boleta · debito · 2 u · total 21420 = costo 21420 + IVA 0 · en "bodega" · [producto-A: 2 × 11900 - 10 % = 21420, costo 10710]
- cambio 6: correccion de ana · numero_documento: "F-1234" → —

## Rechazos al corregir

- un dato bueno y uno malo: 422 en body.lineas[0].cantidad
- sin productos: 422 en body.lineas
- descuento sobre 100: 422 en body.lineas[0].descuento
- proveedor que no existe: 422 en body.proveedor_id
- medio de pago inventado: 422 en body.medio_pago
- fecha que no existe: 422 en body.fecha
- cambiar el número correlativo: 422 en body.numero
- cambiar el estado: 422 en body.estado
- escribir el registro de cambios: 422 en body.cambios
- corregir una que no existe: 404
- anular una que no existe: 404
- corregir con una sesión que no dice el usuario: 401
- anular con una sesión que no dice el usuario: 401

## Anular

- antes: 2 compras · suman 3 u · total 26420 = costo 26420 + IVA 0
- anular: 200 → n.º 1 · 2027-01-20 · Bodega Inventada · boleta · debito · 2 u · total 21420 = costo 21420 + IVA 0 · ANULADA · en "bodega" · [producto-A: 2 × 11900 - 10 % = 21420, costo 10710]
- cambio 7: anulacion de beto · estado: "vigente" → "anulada"
- corregir una anulada: 409
- corregir una anulada sin cambiar nada: 409
- anular una anulada: 409
- después, sigue en el listado pero no suma: 2 compras · suman 1 u · total 5000 = costo 5000 + IVA 0
- n.º 1 · 2027-01-20 · Bodega Inventada · boleta · debito · 2 u · total 21420 = costo 21420 + IVA 0 · ANULADA · en "bodega"
- n.º 2 · 2027-01-16 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0
- solo la vigente: 1 compras · suman 1 u · total 5000 = costo 5000 + IVA 0

## Registro completo de la compra

- 1. correccion de ana, 2 campos
- 2. correccion de beto, 3 campos
- 3. correccion de ana, 2 campos
- 4. correccion de ana, 5 campos
- 5. correccion de ana, 1 campos
- 6. correccion de ana, 1 campos
- 7. anulacion de beto, 1 campos
