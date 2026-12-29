# Compras por HTTP

## Registrar y leer

- parte sin datos: 200, total 0
- factura, 11.900 queda en 10.000 neto: 201 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000]
- boleta, 11.900 queda bruto: 201 → n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0 · [producto-A: 1 × 11900 = 11900, costo 11900]
- factura con redondeo: 201 → n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479 · [11111111-1111-4111-8111-111111111111: 3 × 1000 = 3000, costo 840]
- varias líneas y un producto repetido: 201 → n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072 · [producto-A: 1 × 1000 = 1000, costo 840] · [11111111-1111-4111-8111-111111111111: 5 × 2000 = 10000, costo 1681] · [producto-A: 2 × 990 = 1980, costo 832]
- leer con el id en mayúsculas: 200 → n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900 · [producto-A: 1 × 11900 = 11900, costo 10000]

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

- todas; los rechazos no guardaron nada: total 4
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- enero: total 3
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- un solo día: total 1
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- desde el 20 de enero: total 3
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- hasta el 15 de enero: total 1
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- por proveedor, con el id en mayúsculas: total 1
- n.º 2 · 2027-01-20 · Bodega Inventada · boleta · efectivo · 1 u · total 11900 = costo 11900 + IVA 0
- por producto: total 2
- n.º 4 · 2027-02-01 · Editorial Ficticia · factura · credito · 8 u · total 12980 = costo 10908 + IVA 2072
- n.º 3 · 2027-01-20 · Editorial Ficticia · factura · debito · 3 u · total 3000 = costo 2521 + IVA 479
- enero, proveedor y producto: total 1
- n.º 1 · 2027-01-15 · Editorial Ficticia · factura · transferencia · 1 u · total 11900 = costo 10000 + IVA 1900
- proveedor que no existe: total 0

## Rechazos al filtrar

- hasta anterior a desde: 422 en query.hasta
- fecha que no existe: 422 en query.desde
- proveedor que no es UUID: 422 en query.proveedor_id
