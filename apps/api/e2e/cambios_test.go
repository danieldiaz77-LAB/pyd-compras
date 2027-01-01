//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestCorregirYAnularReal(t *testing.T) {
	jwks, firmar := servidorJWKSConDatos(t)
	t.Cleanup(iniciar(t, "test", baseDePrueba(t), "AUTH_JWKS_URL="+jwks))
	como := func(usuario any) clienteAPI {
		datos := jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix(), "permisos": []string{consultarCompras, operarCompras, administrarCompras}}
		if usuario != nil {
			datos["sub"] = usuario
		}
		return clienteAPI{t: t, token: firmar(datos)}
	}
	ana, beto := como("ana"), como("beto")
	i := nuevoInforme("Corregir y anular compras por HTTP")

	var editorial, bodega datosProveedor
	ana.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Editorial Ficticia", "fijo"), &editorial)
	ana.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Bodega Inventada", "ocasional"), &bodega)
	var compra1, compra2, leida datosCompra
	ana.exigir(201, http.MethodPost, "/api/compras", compra(editorial.ID, "2027-01-15", "factura", lineaCompra(productoA, 1, 11900), lineaCompra(productoB, 2, 1000)), &compra1)
	ana.exigir(201, http.MethodPost, "/api/compras", compra(editorial.ID, "2027-01-16", "boleta", lineaCompra(productoA, 1, 5000)), &compra2)
	if compra1.Cambios == nil {
		t.Fatal("sin cambios debe llegar [], no null")
	}
	ruta := "/api/compras/" + compra1.ID

	// anotar comprueba lo que no va al golden y escribe la compra con su último cambio.
	anotar := func(nombre string, r respuestaAPI, c datosCompra) {
		t.Helper()
		i.linea("%s: %s → %s", nombre, r, c)
		if len(c.Cambios) == 0 {
			i.linea("sin registro de cambios")
			return
		}
		ultimo := c.Cambios[len(c.Cambios)-1]
		if desde := time.Since(ultimo.Fecha); desde < 0 || desde > time.Minute {
			t.Errorf("%s: fecha del cambio %s", nombre, ultimo.Fecha)
		}
		// El proveedor es un id distinto en cada corrida.
		texto := strings.NewReplacer(editorial.ID, "id de Editorial", bodega.ID, "id de Bodega").Replace(ultimo.String())
		i.linea("cambio %d: %s", len(c.Cambios), texto)
	}

	i.seccion("Corregir")
	for _, caso := range []struct {
		nombre  string
		cliente clienteAPI
		cambios map[string]any
	}{
		{"sin cambios", ana, map[string]any{}},
		{"con los mismos valores", ana, map[string]any{"medio_pago": "transferencia", "fecha": "2027-01-15"}},
		{"agregar número y ubicación", ana, map[string]any{"numero_documento": " F-1234 ", "ubicacion": "bodega"}},
		{"otra persona cambia fecha, pago y proveedor", beto, map[string]any{"fecha": "2027-01-20", "medio_pago": "debito", "proveedor_id": strings.ToUpper(bodega.ID)}},
		{"cambiar cantidad y descuento de una línea", ana, map[string]any{"lineas": []any{con(lineaCompra(productoA, 2, 11900), "descuento", 10), lineaCompra(productoB, 2, 1000)}}},
		{"quitar una línea", ana, map[string]any{"lineas": []any{con(lineaCompra(productoA, 2, 11900), "descuento", 10)}}},
		{"pasar a boleta recalcula el costo", ana, map[string]any{"tipo_documento": "boleta"}},
		{"borrar el número", ana, map[string]any{"numero_documento": ""}},
	} {
		r := caso.cliente.exigir(200, http.MethodPatch, "/api/compras/"+strings.ToUpper(compra1.ID), caso.cambios, &leida)
		anotar(caso.nombre, r, leida)
	}

	i.seccion("Rechazos al corregir")
	alCorregir := func(nombre string, cambios any, campo string) rechazo {
		return rechazo{nombre, http.MethodPatch, ruta, cambios, 422, campo}
	}
	ana.comprobarRechazos(i, []rechazo{
		alCorregir("un dato bueno y uno malo", map[string]any{"medio_pago": "credito", "lineas": []any{lineaCompra(productoA, 0, 1)}}, "body.lineas[0].cantidad"),
		alCorregir("sin productos", map[string]any{"lineas": []any{}}, "body.lineas"),
		alCorregir("descuento sobre 100", map[string]any{"lineas": []any{con(lineaCompra(productoA, 1, 1), "descuento", 101)}}, "body.lineas[0].descuento"),
		alCorregir("proveedor que no existe", map[string]any{"medio_pago": "credito", "proveedor_id": idInexistente}, "body.proveedor_id"),
		alCorregir("medio de pago inventado", map[string]any{"medio_pago": "cheque"}, "body.medio_pago"),
		alCorregir("fecha que no existe", map[string]any{"fecha": "2027-02-30"}, "body.fecha"),
		alCorregir("cambiar el número correlativo", map[string]any{"numero": 9}, "body.numero"),
		alCorregir("cambiar el estado", map[string]any{"estado": "anulada"}, "body.estado"),
		alCorregir("escribir el registro de cambios", map[string]any{"cambios": []any{}}, "body.cambios"),
		{"corregir una que no existe", http.MethodPatch, "/api/compras/" + idInexistente, map[string]any{"medio_pago": "debito"}, 404, ""},
		{"anular una que no existe", http.MethodPost, "/api/compras/" + idInexistente + "/anulacion", nil, 404, ""},
	})
	sinUsuario := como(nil)
	sinUsuario.comprobarRechazos(i, []rechazo{
		{"corregir con una sesión que no dice el usuario", http.MethodPatch, ruta, map[string]any{"medio_pago": "credito"}, 401, ""},
		{"anular con una sesión que no dice el usuario", http.MethodPost, ruta + "/anulacion", nil, 401, ""},
	})

	i.seccion("Anular")
	var lista listaCompras
	ana.exigir(200, http.MethodGet, "/api/compras", nil, &lista)
	i.linea("antes: %s", lista)
	r := beto.exigir(200, http.MethodPost, ruta+"/anulacion", nil, &leida)
	anotar("anular", r, leida)
	ana.comprobarRechazos(i, []rechazo{
		{"corregir una anulada", http.MethodPatch, ruta, map[string]any{"medio_pago": "credito"}, 409, ""},
		{"corregir una anulada sin cambiar nada", http.MethodPatch, ruta, map[string]any{}, 409, ""},
		{"anular una anulada", http.MethodPost, ruta + "/anulacion", nil, 409, ""},
	})
	ana.exigir(200, http.MethodGet, "/api/compras", nil, &lista)
	i.linea("después, sigue en el listado pero no suma: %s", lista)
	for _, c := range lista.Compras {
		if c.Cambios != nil {
			t.Errorf("el listado no debe traer los cambios: %s", c)
		}
		i.linea("%s", c)
	}
	ana.exigir(200, http.MethodGet, "/api/compras?hasta=2027-01-16", nil, &lista)
	i.linea("solo la vigente: %s", lista)

	i.seccion("Registro completo de la compra")
	ana.exigir(200, http.MethodGet, ruta, nil, &leida)
	for numero, cambio := range leida.Cambios {
		i.linea("%d. %s de %s, %d campos", numero+1, cambio.Tipo, cambio.UsuarioID, len(cambio.Campos))
	}
	i.comparar(t, "cambios.golden.md")
}
