# Modos de falla técnicos — Hito 0

Este esqueleto no define el servicio ni reemplaza el contrato funcional de Manuel.
Las pruebas deben fallar cuando no exista PostgreSQL real; no usan una base simulada.

| Falla                                              | Protección                                             | Verificación prevista                                        |
| -------------------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------------ |
| Configuración incompleta o puerto distinto de 8080 | Validación al arrancar                                 | Proceso real termina con error                               |
| PostgreSQL inaccesible                             | `/readyz` hace ping con timeout; `/healthz` sigue vivo | E2E con conexión inválida y concurrente                      |
| Filtración del error SQL o credenciales            | Error público genérico RFC 9457                        | E2E compara cuerpo sin detalles internos                     |
| Contrato publicado en producción                   | Registro de docs condicionado por API_ENV              | E2E exige 404 en prod                                        |
| Contrato o tipos desactualizados                   | Regeneración y estado Git, incluidos archivos nuevos   | Script CI falla ante diferencia                              |
| Primer PR sin contrato anterior                    | Inspección del árbol de la base existente              | Se informa primera línea base; errores Git siguen bloqueando |
| Regresión incompatible                             | oasdiff contra SHA base del PR o SHA anterior del push | Prueba con eliminación de operación                          |
| Sonar sin configurar o sin cobertura               | Preflight explícito y Quality Gate bloqueante          | Job falla; no se omite el análisis                           |
| API expuesta sin migrar                            | Compose espera salida exitosa de migrate               | Compose completo y migración PostgreSQL real aprobados       |
| Proxy web sin backend                              | Timeout y respuesta 502 genérica                       | Prueba del servidor SPA                                      |

Los modos de falla de proveedores y compras están al final de este documento. Siguen pendientes
la idempotencia y lo que dependa de G3 y G8 (ver [decisiones.md](decisiones.md)).

## Límites de archivos y arranque

- Una ruta HTTP no debe consultar archivos fuera del bundle ni seguir enlaces simbólicos.
  El servidor carga un catálogo inmutable al iniciar, rechaza enlaces y sirve solo ese catálogo.
  Se prueba un enlace a un archivo externo, traversal codificado y acceso legítimo a assets.
- Configuración inválida, puerto ocupado y healthcheck no saludable deben fallar con salida
  no cero. Los e2e ejecutan los binarios reales y comprueban errores y cierres.
- El generador OpenAPI debe producir el contrato esperado; se ejecuta instrumentado y su
  salida se compara con el contrato versionado, sin excluirlo del alcance de cobertura.

## Proveedores y compras

Todo se prueba por HTTP contra el binario real (`apps/api/e2e`). Los datos están en memoria: se
pierden al reiniciar la API, hasta que el PR 2 los pase a PostgreSQL.

| Falla                                                      | Protección                                              | Respuesta                  | Verificación                             |
| ---------------------------------------------------------- | ------------------------------------------------------- | -------------------------- | ---------------------------------------- |
| Petición sin token, vencido o firmado con otra llave       | `Proteger`                                              | 401                        | `TestAccesoReal`, las 7 operaciones      |
| Token válido sin el permiso de la operación                | `autorizar` compara `x-permiso` con el claim `permisos` | 403                        | `TestAccesoReal`, las 7 operaciones      |
| Una ruta queda montada sin `Proteger`                      | `autorizar` falla cerrada                               | 401                        | `TestAutorizarSegunPermisoDeclarado`     |
| Una operación nueva queda sin permiso o sin probar         | La prueba compara su lista con el contrato publicado    | La prueba falla            | `TestAccesoReal`                         |
| Compra sin productos                                       | Contrato (`minItems`) y service                         | 422 en `body.lineas`       | `TestComprasReal`                        |
| Cantidad o valor en cero, negativo, con decimales o enorme | Contrato (`minimum`, `maximum`, entero) y service       | 422 en la línea y el campo | `TestComprasReal`                        |
| El cliente envía el costo o el total ya calculados         | Los campos desconocidos se rechazan                     | 422 en el campo            | `TestComprasReal`                        |
| El neto se trunca o pierde precisión                       | Cálculo con enteros y redondeo al peso más cercano      | Montos exactos             | `TestNeto`, `TestNetoEsElPesoMasCercano` |
| Costo e IVA no suman el total                              | El IVA es la diferencia entre total y costo             | Siempre suman              | `TestCalcularCompra`                     |
| Descontar IVA con boleta                                   | `calcular` lo hace solo con factura                     | IVA 0 y costo bruto        | `TestCalcularCompra`, `TestComprasReal`  |
| Proveedor que no existe                                    | Se revisa dentro del candado del store                  | 422 en `body.proveedor_id` | `TestComprasReal`                        |
| Período con las fechas al revés                            | Service                                                 | 422 en `query.hasta`       | `TestComprasReal`                        |
| Un servidor en otra zona horaria corre la fecha            | La fecha es un día, sin hora                            | La misma fecha enviada     | `TestFechasSinZonaHoraria`               |
| Un campo repetido en mayúsculas se salta la validación     | `huma.ValidateStrictCasing`                             | 422 en ese campo           | `TestProveedoresReal`                    |
| Compras simultáneas con el mismo número o perdidas         | Candado del store en memoria                            | Números sin repetir        | `TestPeticionesSimultaneasReal`          |
| Dos ediciones de un proveedor se pisan                     | El cambio se aplica dentro del candado                  | Quedan los dos cambios     | `TestPeticionesSimultaneasReal`          |
| Un error no previsto muestra detalles internos             | `errorDeDominio` lo deja solo en el log                 | 500 genérico               | `TestErrorNoPrevistoNoMuestraDetalles`   |
| La misma compra se envía dos veces                         | **Sin protección**                                      | Quedan dos compras         | Pendiente en `decisiones.md`             |

### Protecciones rotas a propósito (29-12-2026)

Cada una se rompió en una copia fuera del repositorio (`go build -overlay`) y se corrieron las
pruebas unitarias y los e2e de proveedores, compras, acceso y simultaneidad.

| Qué se rompió                                   | Qué falló en el e2e                            | Qué falló en los unitarios                                                   |
| ----------------------------------------------- | ---------------------------------------------- | ---------------------------------------------------------------------------- |
| `autorizar` deja de comparar el permiso         | `TestAccesoReal`: 200 donde se esperaba 403    | `TestAutorizarSegunPermisoDeclarado`, `TestPermisosDelTokenLleganAAutorizar` |
| Registrar compras pide `compras:consultar`      | `TestAccesoReal`: no calza con el contrato     | Ninguno                                                                      |
| El neto se trunca en vez de redondear           | `TestComprasReal`: cambia el golden            | `TestNeto`, `TestNetoEsElPesoMasCercano`, `TestCalcularCompra`               |
| El costo total descuenta IVA también con boleta | `TestComprasReal`: cambia el golden            | `TestCalcularCompra`                                                         |
| Se acepta un proveedor que no existe            | `TestComprasReal`: 201 en vez de 422           | `TestReglasAlRegistrarCompra`                                                |
| El filtro `hasta` deja fuera el último día      | `TestComprasReal`: cambia el golden            | `TestFiltrosDeCompras`                                                       |
| Registrar una compra no toma el candado         | `TestPeticionesSimultaneasReal`: la API se cae | Ninguno: solo se nota con peticiones simultáneas                             |
| Editar un proveedor no toma el candado          | `TestPeticionesSimultaneasReal`: la API se cae | Ninguno: solo se nota con peticiones simultáneas                             |
