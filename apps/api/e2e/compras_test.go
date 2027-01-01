//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// Los productos son de otro servicio: aquí basta con textos distintos.
const (
	productoA = "producto-A"
	productoB = "11111111-1111-4111-8111-111111111111"
)

type datosLinea struct {
	ProductoID    string `json:"producto_id"`
	Cantidad      int64  `json:"cantidad"`
	ValorUnitario int64  `json:"valor_unitario"`
	Descuento     int64  `json:"descuento"`
	AfectoIVA     bool   `json:"afecto_iva"`
	CostoUnitario int64  `json:"costo_unitario"`
	Total         int64  `json:"total"`
}

type datosCompra struct {
	ID              string        `json:"id"`
	Numero          int64         `json:"numero"`
	Fecha           string        `json:"fecha"`
	ProveedorID     string        `json:"proveedor_id"`
	ProveedorNombre string        `json:"proveedor_nombre"`
	MedioPago       string        `json:"medio_pago"`
	TipoDocumento   string        `json:"tipo_documento"`
	NumeroDocumento *string       `json:"numero_documento"`
	Ubicacion       *string       `json:"ubicacion"`
	Estado          string        `json:"estado"`
	Unidades        int64         `json:"unidades"`
	Total           int64         `json:"total"`
	IVA             int64         `json:"iva"`
	CostoTotal      int64         `json:"costo_total"`
	Lineas          []datosLinea  `json:"lineas"`
	Cambios         []datosCambio `json:"cambios"`
}

type datosCambio struct {
	Tipo      string    `json:"tipo"`
	UsuarioID string    `json:"usuario_id"`
	Fecha     time.Time `json:"fecha"`
	Campos    []struct {
		Campo   string  `json:"campo"`
		Antes   *string `json:"antes"`
		Despues *string `json:"despues"`
	} `json:"campos"`
}

// String muestra con un guion el valor que no viene en la respuesta.
func (c datosCambio) String() string {
	valor := func(texto *string) string {
		if texto == nil {
			return "—"
		}
		return fmt.Sprintf("%q", *texto)
	}
	texto := c.Tipo + " de " + c.UsuarioID
	for _, campo := range c.Campos {
		texto += fmt.Sprintf(" · %s: %s → %s", campo.Campo, valor(campo.Antes), valor(campo.Despues))
	}
	return texto
}

// String muestra el número, la ubicación, el descuento, la exención y el estado
// anulada solo cuando los hay.
func (c datosCompra) String() string {
	texto := fmt.Sprintf("n.º %d · %s · %s · %s · %s · %d u · total %d = costo %d + IVA %d", c.Numero, c.Fecha, c.ProveedorNombre, c.TipoDocumento, c.MedioPago, c.Unidades, c.Total, c.CostoTotal, c.IVA)
	if c.Estado != "vigente" {
		texto += " · " + strings.ToUpper(c.Estado)
	}
	if c.NumeroDocumento != nil {
		texto += fmt.Sprintf(" · documento %q", *c.NumeroDocumento)
	}
	if c.Ubicacion != nil {
		texto += fmt.Sprintf(" · en %q", *c.Ubicacion)
	}
	for _, l := range c.Lineas {
		detalle := ""
		if l.Descuento != 0 {
			detalle += fmt.Sprintf(" - %d %%", l.Descuento)
		}
		if !l.AfectoIVA {
			detalle += " exenta"
		}
		texto += fmt.Sprintf(" · [%s: %d × %d%s = %d, costo %d]", l.ProductoID, l.Cantidad, l.ValorUnitario, detalle, l.Total, l.CostoUnitario)
	}
	return texto
}

type listaCompras struct {
	Compras []datosCompra `json:"compras"`
	Total   int           `json:"total"`
	Totales struct {
		Unidades   int64 `json:"unidades"`
		Total      int64 `json:"total"`
		IVA        int64 `json:"iva"`
		CostoTotal int64 `json:"costo_total"`
	} `json:"totales"`
}

func (l listaCompras) String() string {
	return fmt.Sprintf("%d compras · suman %d u · total %d = costo %d + IVA %d", l.Total, l.Totales.Unidades, l.Totales.Total, l.Totales.CostoTotal, l.Totales.IVA)
}

func lineaCompra(producto string, cantidad, valor any) map[string]any {
	return map[string]any{"producto_id": producto, "cantidad": cantidad, "valor_unitario": valor}
}

func compra(proveedorID, fecha, documento string, lineas ...map[string]any) map[string]any {
	return map[string]any{"fecha": fecha, "proveedor_id": proveedorID, "medio_pago": "transferencia", "tipo_documento": documento, "lineas": lineas}
}

func TestComprasReal(t *testing.T) {
	cliente := levantarAPI(t, "test")(consultarCompras, operarCompras, administrarCompras)
	i := nuevoInforme("Compras por HTTP")
	var editorial, bodega datosProveedor
	cliente.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Editorial Ficticia", "fijo"), &editorial)
	cliente.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Bodega Inventada", "ocasional"), &bodega)

	i.seccion("Registrar y leer")
	var lista listaCompras
	r := cliente.exigir(200, http.MethodGet, "/api/compras", nil, &lista)
	if lista.Compras == nil {
		t.Fatalf("la lista vacía debe ser [], no null: %s", r.Contenido)
	}
	i.linea("parte sin datos: %s, total %d", r, lista.Total)
	var primera, creada, leida datosCompra
	r = cliente.exigir(201, http.MethodPost, "/api/compras", compra(editorial.ID, "2027-01-15", "factura", lineaCompra(productoA, 1, 11900)), &primera)
	if r.Location != "/api/compras/"+primera.ID {
		t.Fatalf("Location inesperado: %q", r.Location)
	}
	i.linea("factura, 11.900 queda en 10.000 neto: %s → %s", r, primera)
	r = cliente.exigir(201, http.MethodPost, "/api/compras", con(compra(strings.ToUpper(bodega.ID), "2027-01-20", "boleta", lineaCompra(productoA, 1, 11900)), "medio_pago", "efectivo"), &creada)
	i.linea("boleta, 11.900 queda bruto: %s → %s", r, creada)
	r = cliente.exigir(201, http.MethodPost, "/api/compras", con(compra(editorial.ID, "2027-01-20", "factura", lineaCompra(productoB, 3, 1000)), "medio_pago", "debito"), &creada)
	i.linea("factura con redondeo: %s → %s", r, creada)
	r = cliente.exigir(201, http.MethodPost, "/api/compras", con(compra(editorial.ID, "2027-02-01", "factura", lineaCompra(productoA, 1, 1000), lineaCompra(productoB, 5, 2000), lineaCompra(productoA, 2, 990)), "medio_pago", "credito"), &creada)
	i.linea("varias líneas y un producto repetido: %s → %s", r, creada)
	r = cliente.exigir(200, http.MethodGet, "/api/compras/"+strings.ToUpper(primera.ID), nil, &leida)
	i.linea("leer con el id en mayúsculas: %s → %s", r, leida)

	i.seccion("Descuento, exentas, número y ubicación")
	conDescuento := con(lineaCompra(productoA, 2, 11900), "descuento", 10)
	sinIVA := con(lineaCompra(productoB, 1, 5000), "afecto_iva", false)
	for _, caso := range []struct {
		nombre string
		cuerpo map[string]any
	}{
		{"factura, 2 × 11.900 con 10 %", compra(editorial.ID, "2027-05-01", "factura", conDescuento)},
		{"boleta, 2 × 11.900 con 10 %", compra(editorial.ID, "2027-05-02", "boleta", conDescuento)},
		{"factura con una línea afecta y otra exenta", compra(editorial.ID, "2027-05-03", "factura", con(lineaCompra(productoA, 1, 11900), "afecto_iva", true), sinIVA)},
		{"descuento de 100 %", compra(editorial.ID, "2027-05-04", "factura", con(lineaCompra(productoA, 1, 1000), "descuento", 100))},
		{"afecto_iva y descuento en null valen lo mismo que no enviarlos", compra(editorial.ID, "2027-05-05", "factura", map[string]any{"producto_id": productoA, "cantidad": 1, "valor_unitario": 11900, "afecto_iva": nil, "descuento": nil})},
		{"con número y ubicación", con(con(compra(editorial.ID, "2027-05-05", "boleta", sinIVA), "numero_documento", " F-1234 "), "ubicacion", "tienda_movil")},
	} {
		r = cliente.exigir(201, http.MethodPost, "/api/compras", caso.cuerpo, &creada)
		i.linea("%s: %s → %s", caso.nombre, r, creada)
	}
	r = cliente.exigir(200, http.MethodGet, "/api/compras/"+creada.ID, nil, &leida)
	i.linea("leer la última: %s → %s", r, leida)

	i.seccion("Rechazos al registrar")
	valida := compra(editorial.ID, "2027-03-01", "factura", lineaCompra(productoA, 1, 1000))
	alCrear := func(nombre string, cuerpo any, estado int, campo string) rechazo {
		return rechazo{nombre, http.MethodPost, "/api/compras", cuerpo, estado, campo}
	}
	conLinea := func(linea map[string]any) map[string]any {
		return con(valida, "lineas", []map[string]any{lineaCompra(productoB, 1, 1), linea})
	}
	cliente.comprobarRechazos(i, []rechazo{
		alCrear("sin productos", con(valida, "lineas", []any{}), 422, "body.lineas"),
		alCrear("sin el campo lineas", con(valida, "lineas", nil), 422, "body.lineas"),
		alCrear("201 líneas", con(valida, "lineas", slices.Repeat([]map[string]any{lineaCompra(productoA, 1, 1)}, 201)), 422, "body.lineas"),
		alCrear("cantidad cero", conLinea(lineaCompra(productoA, 0, 1000)), 422, "body.lineas[1].cantidad"),
		alCrear("cantidad negativa", conLinea(lineaCompra(productoA, -1, 1000)), 422, "body.lineas[1].cantidad"),
		alCrear("cantidad con decimales", conLinea(lineaCompra(productoA, 1.5, 1000)), 422, "body.lineas[1].cantidad"),
		alCrear("cantidad sobre el máximo", conLinea(lineaCompra(productoA, 100001, 1000)), 422, "body.lineas[1].cantidad"),
		alCrear("valor cero", conLinea(lineaCompra(productoA, 1, 0)), 422, "body.lineas[1].valor_unitario"),
		alCrear("valor negativo", conLinea(lineaCompra(productoA, 1, -1)), 422, "body.lineas[1].valor_unitario"),
		alCrear("valor con decimales", conLinea(lineaCompra(productoA, 1, 99.5)), 422, "body.lineas[1].valor_unitario"),
		alCrear("valor como texto", conLinea(lineaCompra(productoA, 1, "1000")), 422, "body.lineas[1].valor_unitario"),
		alCrear("valor sobre el máximo", conLinea(lineaCompra(productoA, 1, 100000001)), 422, "body.lineas[1].valor_unitario"),
		alCrear("descuento negativo", conLinea(con(lineaCompra(productoA, 1, 1000), "descuento", -1)), 422, "body.lineas[1].descuento"),
		alCrear("descuento sobre 100", conLinea(con(lineaCompra(productoA, 1, 1000), "descuento", 101)), 422, "body.lineas[1].descuento"),
		alCrear("descuento con decimales", conLinea(con(lineaCompra(productoA, 1, 1000), "descuento", 12.5)), 422, "body.lineas[1].descuento"),
		alCrear("afecto_iva como texto", conLinea(con(lineaCompra(productoA, 1, 1000), "afecto_iva", "no")), 422, "body.lineas[1].afecto_iva"),
		alCrear("ubicación inventada", con(valida, "ubicacion", "camioneta"), 422, "body.ubicacion"),
		alCrear("número de documento de 51 letras", con(valida, "numero_documento", strings.Repeat("1", 51)), 422, "body.numero_documento"),
		alCrear("línea sin cantidad", conLinea(con(lineaCompra(productoA, 1, 1), "cantidad", nil)), 422, "body.lineas[1].cantidad"),
		alCrear("producto con espacios", conLinea(lineaCompra("a b", 1, 1000)), 422, "body.lineas[1].producto_id"),
		alCrear("producto de 101 letras", conLinea(lineaCompra(strings.Repeat("a", 101), 1, 1000)), 422, "body.lineas[1].producto_id"),
		alCrear("costo enviado por el cliente", conLinea(con(lineaCompra(productoA, 1, 1000), "costo_unitario", 1)), 422, "body.lineas[1].costo_unitario"),
		alCrear("total enviado por el cliente", con(valida, "total", 1), 422, "body.total"),
		alCrear("proveedor que no existe", con(valida, "proveedor_id", idInexistente), 422, "body.proveedor_id"),
		alCrear("documento inventado", con(valida, "tipo_documento", "guia"), 422, "body.tipo_documento"),
		alCrear("medio de pago inventado", con(valida, "medio_pago", "cheque"), 422, "body.medio_pago"),
		alCrear("sin medio de pago", con(valida, "medio_pago", nil), 422, "body.medio_pago"),
		alCrear("fecha que no existe", con(valida, "fecha", "2027-02-30"), 422, "body.fecha"),
		{"leer una que no existe", http.MethodGet, "/api/compras/" + idInexistente, nil, 404, ""},
		{"id que no es UUID", http.MethodGet, "/api/compras/1", nil, 422, "path.id, path.id"},
	})

	i.seccion("Listar y filtrar")
	for _, filtro := range []struct{ nombre, consulta string }{
		{"todas; los rechazos no guardaron nada", ""},
		{"enero", "?desde=2027-01-01&hasta=2027-01-31"},
		{"un solo día", "?desde=2027-01-15&hasta=2027-01-15"},
		{"desde el 20 de enero", "?desde=2027-01-20"},
		{"hasta el 15 de enero", "?hasta=2027-01-15"},
		{"por proveedor, con el id en mayúsculas", "?proveedor_id=" + strings.ToUpper(bodega.ID)},
		{"por producto", "?producto_id=" + productoB},
		{"enero, proveedor y producto", "?desde=2027-01-01&hasta=2027-01-31&proveedor_id=" + editorial.ID + "&producto_id=" + productoA},
		{"proveedor que no existe", "?proveedor_id=" + idInexistente},
	} {
		lista = listaCompras{}
		cliente.exigir(200, http.MethodGet, "/api/compras"+filtro.consulta, nil, &lista)
		i.linea("%s: %s", filtro.nombre, lista)
		for _, c := range lista.Compras {
			if c.Lineas != nil {
				t.Errorf("el listado no debe traer líneas: %s", c)
			}
			i.linea("%s", c)
		}
	}

	i.seccion("Rechazos al filtrar")
	cliente.comprobarRechazos(i, []rechazo{
		{"hasta anterior a desde", http.MethodGet, "/api/compras?desde=2027-01-02&hasta=2027-01-01", nil, 422, "query.hasta"},
		{"fecha que no existe", http.MethodGet, "/api/compras?desde=2027-02-30", nil, 422, "query.desde"},
		{"proveedor que no es UUID", http.MethodGet, "/api/compras?proveedor_id=1", nil, 422, "query.proveedor_id"},
	})
	i.comparar(t, "compras.golden.md")
}

// La fecha es un día sin hora: la zona horaria del servidor no debe correrla.
func TestFechasSinZonaHoraria(t *testing.T) {
	for _, zona := range []string{"UTC", "Pacific/Auckland"} {
		t.Run(zona, func(t *testing.T) {
			cliente := levantarAPI(t, "test", "TZ="+zona)(consultarCompras, operarCompras, administrarCompras)
			var p datosProveedor
			var lista listaCompras
			cliente.exigir(201, http.MethodPost, "/api/proveedores", proveedor("Proveedor", "fijo"), &p)
			cliente.exigir(201, http.MethodPost, "/api/compras", compra(p.ID, "2027-04-04", "boleta", lineaCompra(productoA, 1, 1)), nil)
			cliente.exigir(200, http.MethodGet, "/api/compras?desde=2027-04-04&hasta=2027-04-04", nil, &lista)
			if lista.Total != 1 || lista.Compras[0].Fecha != "2027-04-04" {
				t.Fatalf("la zona %s corrió la fecha: %+v", zona, lista)
			}
		})
	}
}
