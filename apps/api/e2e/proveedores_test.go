//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type datosProveedor struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
}

func (p datosProveedor) String() string { return fmt.Sprintf("%s · %s", p.Nombre, p.Tipo) }

type listaProveedores struct {
	Proveedores []datosProveedor `json:"proveedores"`
	Total       int              `json:"total"`
}

func proveedor(nombre, tipo string) map[string]any {
	return map[string]any{"nombre": nombre, "tipo": tipo}
}

func TestProveedoresReal(t *testing.T) {
	admin := levantarAPI(t, "test")(consultarCompras, administrarCompras)
	i := nuevoInforme("Proveedores por HTTP")

	i.seccion("Crear y leer")
	var lista listaProveedores
	r := admin.exigir(200, http.MethodGet, "/api/proveedores", nil, &lista)
	if lista.Proveedores == nil {
		t.Fatalf("la lista vacía debe ser [], no null: %s", r.Contenido)
	}
	i.linea("parte sin datos: %s, total %d", r, lista.Total)
	var fijo, ocasional, repetido, leido datosProveedor
	r = admin.exigir(201, http.MethodPost, "/api/proveedores", proveedor("  Editorial Ficticia ", "fijo"), &fijo)
	if r.Location != "/api/proveedores/"+fijo.ID {
		t.Fatalf("Location inesperado: %q", r.Location)
	}
	i.linea("crear, quitando espacios de los bordes: %s → %s", r, fijo)
	r = admin.exigir(201, http.MethodPost, "/api/proveedores", proveedor("bodega inventada", "ocasional"), &ocasional)
	i.linea("crear ocasional: %s → %s", r, ocasional)
	r = admin.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Editorial Ficticia", "ocasional"), &repetido)
	i.linea("crear con un nombre repetido: %s → %s, con otro id: %t", r, repetido, repetido.ID != fijo.ID)
	ruta := "/api/proveedores/" + fijo.ID
	r = admin.exigir(200, http.MethodGet, "/api/proveedores/"+strings.ToUpper(fijo.ID), nil, &leido)
	i.linea("leer con el id en mayúsculas: %s → %s", r, leido)

	i.seccion("Rechazos al crear")
	valido := proveedor("Rechazado", "fijo")
	alCrear := func(nombre string, cuerpo any, estado int, campo string) rechazo {
		return rechazo{nombre, http.MethodPost, "/api/proveedores", cuerpo, estado, campo}
	}
	admin.comprobarRechazos(i, []rechazo{
		alCrear("sin nombre", con(valido, "nombre", nil), 422, "body.nombre"),
		alCrear("nombre vacío", con(valido, "nombre", ""), 422, "body.nombre"),
		alCrear("nombre solo con espacios", con(valido, "nombre", "   "), 422, "body.nombre"),
		alCrear("nombre de 201 letras", con(valido, "nombre", strings.Repeat("a", 201)), 422, "body.nombre"),
		alCrear("sin tipo", con(valido, "tipo", nil), 422, "body.tipo"),
		alCrear("tipo inventado", con(valido, "tipo", "mayorista"), 422, "body.tipo"),
		alCrear("campo desconocido", con(valido, "rubro", "Libros"), 422, "body.rubro"),
		alCrear("campo repetido en mayúsculas", con(valido, "NOMBRE", ""), 422, "body.NOMBRE"),
		alCrear("JSON mal formado", "{", 400, "body"),
	})

	i.seccion("Editar")
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{}, &leido)
	i.linea("sin cambios: %s → %s", r, leido)
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{"nombre": " Editorial Renombrada "}, &leido)
	i.linea("solo el nombre: %s → %s", r, leido)
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{"tipo": "ocasional"}, &leido)
	i.linea("solo el tipo: %s → %s", r, leido)

	i.seccion("Rechazos al editar y al leer")
	alEditar := func(nombre string, cambios map[string]any, campo string) rechazo {
		return rechazo{nombre, http.MethodPatch, ruta, cambios, 422, campo}
	}
	admin.comprobarRechazos(i, []rechazo{
		alEditar("un dato bueno y uno malo", map[string]any{"tipo": "fijo", "nombre": "  "}, "body.nombre"),
		alEditar("tipo inventado", map[string]any{"tipo": "mayorista"}, "body.tipo"),
		alEditar("cambiar el id", map[string]any{"id": idInexistente}, "body.id"),
		{"editar uno que no existe", http.MethodPatch, "/api/proveedores/" + idInexistente, map[string]any{"nombre": "X"}, 404, ""},
		{"leer uno que no existe", http.MethodGet, "/api/proveedores/" + idInexistente, nil, 404, ""},
		{"id que no es UUID", http.MethodGet, "/api/proveedores/123", nil, 422, "path.id, path.id"},
	})

	i.seccion("Lista final, ordenada por nombre")
	admin.exigir(200, http.MethodGet, "/api/proveedores", nil, &lista)
	i.linea("los rechazos no crearon ni cambiaron nada: total %d", lista.Total)
	for _, p := range lista.Proveedores {
		i.linea("%s", p)
	}
	i.comparar(t, "proveedores.golden.md")
}
