//go:build e2e

package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAccesoReal prueba cada operación con cada tipo de token. Primero van todos
// los rechazos y al final se lee que ninguno dejó cambios.
func TestAccesoReal(t *testing.T) {
	jwks, firmar := servidorJWKS(t)
	_, firmarConOtraLlave := servidorJWKS(t)
	t.Cleanup(iniciar(t, "test", baseDePrueba(t), "AUTH_JWKS_URL="+jwks))
	todos := []string{consultarCompras, operarCompras, administrarCompras}
	conToken := func(token string) clienteAPI { return clienteAPI{t: t, token: token} }
	completo := conToken(firmar(time.Hour, todos...))

	var p datosProveedor
	var c datosCompra
	completo.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Protegido", "fijo"), &p)
	nuevaCompra := compra(p.ID, "2027-01-15", "factura", lineaCompra(productoA, 1, 11900))
	completo.exigir(201, http.MethodPost, "/api/compras", nuevaCompra, &c)

	operaciones := []struct {
		metodo, ruta, nombre string
		cuerpo               any
		permiso              string
		exito                int
	}{
		{http.MethodGet, "/api/proveedores", "/api/proveedores", nil, consultarCompras, 200},
		{http.MethodPost, "/api/proveedores", "/api/proveedores", proveedor("Intruso", "fijo"), administrarCompras, 201},
		{http.MethodGet, "/api/proveedores/" + p.ID, "/api/proveedores/{id}", nil, consultarCompras, 200},
		{http.MethodPatch, "/api/proveedores/" + p.ID, "/api/proveedores/{id}", map[string]any{"nombre": "Alterado"}, administrarCompras, 200},
		{http.MethodGet, "/api/compras", "/api/compras", nil, consultarCompras, 200},
		{http.MethodPost, "/api/compras", "/api/compras", nuevaCompra, operarCompras, 201},
		{http.MethodGet, "/api/compras/" + c.ID, "/api/compras/{id}", nil, consultarCompras, 200},
		{http.MethodPatch, "/api/compras/" + c.ID, "/api/compras/{id}", map[string]any{"medio_pago": "debito"}, operarCompras, 200},
		// Va al final: una compra anulada ya no se puede corregir.
		{http.MethodPost, "/api/compras/" + c.ID + "/anulacion", "/api/compras/{id}/anulacion", nil, operarCompras, 200},
	}

	// La lista de arriba debe ser la del contrato: una operación nueva sin probar,
	// o publicada sin permiso, hace fallar la prueba.
	var contrato struct {
		Paths map[string]map[string]struct {
			Permiso string `json:"x-permiso"`
		} `json:"paths"`
	}
	completo.exigir(200, http.MethodGet, "/api/openapi.json", nil, &contrato)
	var publicadas, probadas []string
	for ruta, metodos := range contrato.Paths {
		for metodo, operacion := range metodos {
			if ruta != "/healthz" && ruta != "/readyz" {
				publicadas = append(publicadas, strings.ToUpper(metodo)+" "+ruta+" "+operacion.Permiso)
			}
		}
	}
	for _, op := range operaciones {
		probadas = append(probadas, op.metodo+" "+op.nombre+" "+op.permiso)
	}
	slices.Sort(publicadas)
	slices.Sort(probadas)
	if !slices.Equal(publicadas, probadas) {
		t.Fatalf("el contrato publica\n%q\ny se prueban\n%q", publicadas, probadas)
	}

	i := nuevoInforme("Acceso por operación")
	i.seccion("Rechazos")
	for _, op := range operaciones {
		// Todos los permisos del servicio menos el que pide la operación.
		equivocados := slices.DeleteFunc(slices.Clone(todos), func(permiso string) bool { return permiso == op.permiso })
		estados := []any{op.metodo, op.nombre}
		for _, caso := range []struct {
			nombre, token string
			esperado      int
		}{
			{"sin token", "", 401},
			{"vencido", firmar(-time.Minute, todos...), 401},
			{"firmado con otra llave", firmarConOtraLlave(time.Hour, todos...), 401},
			{"sin permisos", firmar(time.Hour), 403},
			{"con los otros permisos", firmar(time.Hour, equivocados...), 403},
		} {
			r := conToken(caso.token).pedir(op.metodo, op.ruta, op.cuerpo, nil)
			estados = append(estados, r.Estado)
			if r.Estado != caso.esperado {
				t.Errorf("%s %s %s: esperado %d, recibido %d", op.metodo, op.nombre, caso.nombre, caso.esperado, r.Estado)
			}
		}
		i.linea("%s %s: sin token %d, vencido %d, otra llave %d, sin permisos %d, con los otros permisos %d", estados...)
	}

	i.seccion("Los rechazos no dejaron cambios")
	var proveedores listaProveedores
	var compras listaCompras
	completo.exigir(200, http.MethodGet, "/api/proveedores", nil, &proveedores)
	completo.exigir(200, http.MethodGet, "/api/compras", nil, &compras)
	i.linea("proveedores: %d", proveedores.Total)
	for _, leido := range proveedores.Proveedores {
		i.linea("%s", leido)
	}
	i.linea("compras: %d", compras.Total)
	completo.exigir(200, http.MethodGet, "/api/compras/"+c.ID, nil, &c)
	i.linea("%s, con %d cambios", c, len(c.Cambios))

	i.seccion("Solo con el permiso correcto")
	for _, op := range operaciones {
		r := conToken(firmar(time.Hour, op.permiso)).exigir(op.exito, op.metodo, op.ruta, op.cuerpo, nil)
		i.linea("%s %s con %s: %s", op.metodo, op.nombre, op.permiso, r)
	}
	i.comparar(t, "acceso.golden.md")
}

// Sin AUTH_JWKS_URL, que solo se permite en dev y test, no se pide sesión.
func TestSinJWKSNoPideSesion(t *testing.T) {
	t.Cleanup(iniciar(t, "test", baseDePrueba(t)))
	cliente := clienteAPI{t: t}
	var p datosProveedor
	var c datosCompra
	cliente.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Local", "fijo"), &p)
	cliente.exigir(201, http.MethodPost, "/api/compras", compra(p.ID, "2027-01-15", "boleta", lineaCompra(productoA, 1, 1)), &c)
	cliente.exigir(200, http.MethodPost, "/api/compras/"+c.ID+"/anulacion", nil, &c)
	if len(c.Cambios) != 1 || c.Cambios[0].UsuarioID != "sin-sesion" {
		t.Fatalf("autor inesperado: %v", c.Cambios)
	}
}
