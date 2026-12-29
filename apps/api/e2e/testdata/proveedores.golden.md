# Proveedores por HTTP

## Crear y leer

- parte sin datos: 200, total 0
- crear, quitando espacios de los bordes: 201 → Editorial Ficticia · fijo
- crear ocasional: 201 → bodega inventada · ocasional
- crear con un nombre repetido: 201 → Editorial Ficticia · ocasional, con otro id: true
- leer con el id en mayúsculas: 200 → Editorial Ficticia · fijo

## Rechazos al crear

- sin nombre: 422 en body.nombre
- nombre vacío: 422 en body.nombre
- nombre solo con espacios: 422 en body.nombre
- nombre de 201 letras: 422 en body.nombre
- sin tipo: 422 en body.tipo
- tipo inventado: 422 en body.tipo
- campo desconocido: 422 en body.rubro
- campo repetido en mayúsculas: 422 en body.NOMBRE
- JSON mal formado: 400 en body

## Editar

- sin cambios: 200 → Editorial Ficticia · fijo
- solo el nombre: 200 → Editorial Renombrada · fijo
- solo el tipo: 200 → Editorial Renombrada · ocasional

## Rechazos al editar y al leer

- un dato bueno y uno malo: 422 en body.nombre
- tipo inventado: 422 en body.tipo
- cambiar el id: 422 en body.id
- editar uno que no existe: 404
- leer uno que no existe: 404
- id que no es UUID: 422 en path.id, path.id

## Lista final, ordenada por nombre

- los rechazos no crearon ni cambiaron nada: total 3
- bodega inventada · ocasional
- Editorial Ficticia · ocasional
- Editorial Renombrada · ocasional
