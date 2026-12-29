# Acceso por operación

## Rechazos

- GET /api/proveedores: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- POST /api/proveedores: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/proveedores/{id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- PATCH /api/proveedores/{id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/compras: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- POST /api/compras: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/compras/{id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403

## Los rechazos no dejaron cambios

- proveedores: 1
- Protegido · fijo
- compras: 1

## Solo con el permiso correcto

- GET /api/proveedores con compras:consultar: 200
- POST /api/proveedores con compras:administrar: 201
- GET /api/proveedores/{id} con compras:consultar: 200
- PATCH /api/proveedores/{id} con compras:administrar: 200
- GET /api/compras con compras:consultar: 200
- POST /api/compras con compras:operar: 201
- GET /api/compras/{id} con compras:consultar: 200
