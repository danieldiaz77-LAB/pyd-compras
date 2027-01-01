# Compras por HTTP

## Registrar y leer

- parte sin datos: 200, total 0
- factura, 11.900 queda en 10.000 neto: 201 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000]
- boleta, 11.900 queda bruto: 201 → n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0 · [producto-A: 1 × 11900 = 11900, costo 11900]
- factura con redondeo: 201 → n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479 · [11111111-1111-4111-8111-111111111111: 3 × 1000 = 3000, costo 840]
- varias líneas y un producto repetido: 201 → n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072 · [producto-A: 1 × 1000 = 1000, costo 840] · [11111111-1111-4111-8111-111111111111: 5 × 2000 = 10000, costo 1681] · [producto-A: 2 × 990 = 1980, costo 832]
- leer con el id en mayúsculas: 200 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000]

## Descuento, exentas, número y ubicación

- factura, 2 × 11.900 con 10 %: 201 → n.º 5 · 2027-05-01 · Editorial Ficticia · factura · transferencia · 2 u · total 21420 = costo 18000 + IVA 3420 · [producto-A: 2 × 11900 - 10 % = 21420, costo 9000]
- boleta, 2 × 11.900 con 10 %: 201 → n.º 6 · 2027-05-02 · Editorial Ficticia · boleta · transferencia · 2 u · total 21420 = costo 21420 + IVA 0 · [producto-A: 2 × 11900 - 10 % = 21420, costo 10710]
- factura con una línea afecta y otra exenta: 201 → n.º 7 · 2027-05-03 · Editorial Ficticia · factura · transferencia · 2 u · total 16900 = costo 15000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000] · [11111111-1111-4111-8111-111111111111: 1 × 5000 exenta = 5000, costo 5000]
- descuento de 100 %: 201 → n.º 8 · 2027-05-04 · Editorial Ficticia · factura · transferencia · 1 u · total 0 = costo 0 + IVA 0 · [producto-A: 1 × 1000 - 100 % = 0, costo 0]
- afecto_iva y descuento en null valen lo mismo que no enviarlos: 201 → n.º 9 · 2027-05-05 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000]
- con número y ubicación: 201 → n.º 10 · 2027-05-05 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0 · documento "F-1234" · en "tienda_movil" · [11111111-1111-4111-8111-111111111111: 1 × 5000 exenta = 5000, costo 5000]
- leer la última: 200 → n.º 10 · 2027-05-05 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0 · documento "F-1234" · en "tienda_movil" · [11111111-1111-4111-8111-111111111111: 1 × 5000 exenta = 5000, costo 5000]

## Rechazos al registrar

- sin productos: 422 en body.lineas
- sin el campo lineas: 422 en body.lineas
- 201 líneas: 422 en body.lineas
- cantidad cero: 422 en body.lineas[1].cantidad
- cantidad negativa: 422 en body.lineas[1].cantidad
- cantidad con decimales: 422 en body.lineas[1].cantidad
- cantidad sobre el máximo: 422 en body.lineas[1].cantidad
- valor cero: 422 en body.lineas[1].valor_unitario
- valor negativo: 422 en body.lineas[1].valor_unitario
- valor con decimales: 422 en body.lineas[1].valor_unitario
- valor como texto: 422 en body.lineas[1].valor_unitario
- valor sobre el máximo: 422 en body.lineas[1].valor_unitario
- descuento negativo: 422 en body.lineas[1].descuento
- descuento sobre 100: 422 en body.lineas[1].descuento
- descuento con decimales: 422 en body.lineas[1].descuento
- afecto_iva como texto: 422 en body.lineas[1].afecto_iva
- ubicación inventada: 422 en body.ubicacion
- número de documento de 51 letras: 422 en body.numero_documento
- línea sin cantidad: 422 en body.lineas[1].cantidad
- producto con espacios: 422 en body.lineas[1].producto_id
- producto de 101 letras: 422 en body.lineas[1].producto_id
- costo enviado por el cliente: 422 en body.lineas[1].costo_unitario
- total enviado por el cliente: 422 en body.total
- proveedor que no existe: 422 en body.proveedor_id
- documento inventado: 422 en body.tipo_documento
- medio de pago inventado: 422 en body.medio_pago
- sin medio de pago: 422 en body.medio_pago
- fecha que no existe: 422 en body.fecha
- leer una que no existe: 404
- id que no es UUID: 422 en path.id, path.id

## Listar y filtrar

- todas; los rechazos no guardaron nada: 10 compras · suman 22 u · total 116420 = costo 104749 + IVA 11671
- n.º 10 · 2027-05-05 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0 · documento "F-1234" · en "tienda_movil"
- n.º 9 · 2027-05-05 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- n.º 8 · 2027-05-04 · Editorial Ficticia · factura · transferencia · 1 u · total 0 = costo 0 + IVA 0
- n.º 7 · 2027-05-03 · Editorial Ficticia · factura · transferencia · 2 u · total 16900 = costo 15000 + IVA 1900
- n.º 6 · 2027-05-02 · Editorial Ficticia · boleta · transferencia · 2 u · total 21420 = costo 21420 + IVA 0
- n.º 5 · 2027-05-01 · Editorial Ficticia · factura · transferencia · 2 u · total 21420 = costo 18000 + IVA 3420
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- enero: 3 compras · suman 5 u · total 26800 = costo 24421 + IVA 2379
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- un solo día: 1 compras · suman 1 u · total 11900 = costo 10000 + IVA 1900
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- desde el 20 de enero: 9 compras · suman 21 u · total 104520 = costo 94749 + IVA 9771
- n.º 10 · 2027-05-05 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0 · documento "F-1234" · en "tienda_movil"
- n.º 9 · 2027-05-05 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- n.º 8 · 2027-05-04 · Editorial Ficticia · factura · transferencia · 1 u · total 0 = costo 0 + IVA 0
- n.º 7 · 2027-05-03 · Editorial Ficticia · factura · transferencia · 2 u · total 16900 = costo 15000 + IVA 1900
- n.º 6 · 2027-05-02 · Editorial Ficticia · boleta · transferencia · 2 u · total 21420 = costo 21420 + IVA 0
- n.º 5 · 2027-05-01 · Editorial Ficticia · factura · transferencia · 2 u · total 21420 = costo 18000 + IVA 3420
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- hasta el 15 de enero: 1 compras · suman 1 u · total 11900 = costo 10000 + IVA 1900
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- por proveedor, con el id en mayúsculas: 1 compras · suman 1 u · total 11900 = costo 11900 + IVA 0
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- por producto: 4 compras · suman 14 u · total 37880 = costo 33429 + IVA 4451
- n.º 10 · 2027-05-05 · Editorial Ficticia · boleta · transferencia · 1 u · total 5000 = costo 5000 + IVA 0 · documento "F-1234" · en "tienda_movil"
- n.º 7 · 2027-05-03 · Editorial Ficticia · factura · transferencia · 2 u · total 16900 = costo 15000 + IVA 1900
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- enero, proveedor y producto: 1 compras · suman 1 u · total 11900 = costo 10000 + IVA 1900
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- proveedor que no existe: 0 compras · suman 0 u · total 0 = costo 0 + IVA 0

## Rechazos al filtrar

- hasta anterior a desde: 422 en query.hasta
- fecha que no existe: 422 en query.desde
- proveedor que no es UUID: 422 en query.proveedor_id
