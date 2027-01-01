package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

func dia(texto string) time.Time {
	fecha, err := time.Parse(time.DateOnly, texto)
	if err != nil {
		panic(err)
	}
	return fecha
}

func compraValida(proveedorID string) NuevaCompra {
	return NuevaCompra{
		Fecha: dia("2027-01-15"), ProveedorID: proveedorID, MedioPago: "efectivo", TipoDocumento: documentoFactura,
		Lineas: []NuevaLinea{{ProductoID: "a", Cantidad: 1, ValorUnitario: 11900, AfectoIVA: true}, {ProductoID: "b", Cantidad: 2, ValorUnitario: 1000, AfectoIVA: true}},
	}
}

func TestReglasAlRegistrarCompra(t *testing.T) {
	for _, caso := range []struct {
		nombre  string
		cambiar func(*NuevaCompra)
		campo   string
	}{
		{"válida", func(*NuevaCompra) {}, ""},
		{"el mismo producto en dos líneas", func(c *NuevaCompra) { c.Lineas[1].ProductoID = "a" }, ""},
		{"en los máximos", func(c *NuevaCompra) {
			c.Lineas = slices.Repeat([]NuevaLinea{{ProductoID: "a", Cantidad: maximaCantidad, ValorUnitario: maximoValor}}, maximoLineas)
		}, ""},
		{"sin líneas", func(c *NuevaCompra) { c.Lineas = nil }, "lineas"},
		{"con una línea de más", func(c *NuevaCompra) { c.Lineas = slices.Repeat(c.Lineas[:1], maximoLineas+1) }, "lineas"},
		{"sin producto", func(c *NuevaCompra) { c.Lineas[0].ProductoID = "" }, "lineas[0].producto_id"},
		{"cantidad cero", func(c *NuevaCompra) { c.Lineas[1].Cantidad = 0 }, "lineas[1].cantidad"},
		{"cantidad negativa", func(c *NuevaCompra) { c.Lineas[0].Cantidad = -1 }, "lineas[0].cantidad"},
		{"cantidad sobre el máximo", func(c *NuevaCompra) { c.Lineas[0].Cantidad = maximaCantidad + 1 }, "lineas[0].cantidad"},
		{"valor cero", func(c *NuevaCompra) { c.Lineas[1].ValorUnitario = 0 }, "lineas[1].valor_unitario"},
		{"valor negativo", func(c *NuevaCompra) { c.Lineas[0].ValorUnitario = -1 }, "lineas[0].valor_unitario"},
		{"valor sobre el máximo", func(c *NuevaCompra) { c.Lineas[0].ValorUnitario = maximoValor + 1 }, "lineas[0].valor_unitario"},
		{"descuento en los límites", func(c *NuevaCompra) { c.Lineas[0].Descuento, c.Lineas[1].Descuento = 0, 100 }, ""},
		{"descuento negativo", func(c *NuevaCompra) { c.Lineas[0].Descuento = -1 }, "lineas[0].descuento"},
		{"descuento sobre 100", func(c *NuevaCompra) { c.Lineas[1].Descuento = 101 }, "lineas[1].descuento"},
		{"proveedor que no existe", func(c *NuevaCompra) { c.ProveedorID = "x" }, "proveedor_id"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio := Nuevo(store.NuevaMemoria())
			datos := compraValida(crearProveedor(t, servicio, "Editorial").ID)
			caso.cambiar(&datos)
			compra, err := servicio.RegistrarCompra(context.Background(), datos)
			exigirCampo(t, err, caso.campo)
			guardadas, _ := servicio.ListarCompras(context.Background(), store.FiltroCompras{})
			if err != nil {
				if len(guardadas) != 0 {
					t.Fatal("el rechazo dejó una compra guardada")
				}
				return
			}
			if len(guardadas) != 1 || compra.Numero != 1 || compra.ProveedorNombre != "Editorial" {
				t.Fatalf("quedó %+v", compra)
			}
		})
	}
}

func TestDatosOpcionalesDeLaCompra(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	datos := compraValida(crearProveedor(t, servicio, "Editorial").ID)
	for _, caso := range []struct{ numero, ubicacion, numeroFinal string }{
		{"", "", ""},
		{"  F-1234 ", "tienda_movil", "F-1234"},
		{"   ", "bodega", ""},
	} {
		datos.NumeroDocumento, datos.Ubicacion = caso.numero, caso.ubicacion
		creada, err := servicio.RegistrarCompra(context.Background(), datos)
		if err != nil {
			t.Fatal(err)
		}
		leida, err := servicio.ObtenerCompra(context.Background(), creada.ID)
		if err != nil || leida.NumeroDocumento != caso.numeroFinal || leida.Ubicacion != caso.ubicacion {
			t.Errorf("con %q y %q quedó %q y %q, error %v", caso.numero, caso.ubicacion, leida.NumeroDocumento, leida.Ubicacion, err)
		}
	}
}

func TestFiltrosDeCompras(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	uno, otro := crearProveedor(t, servicio, "Uno").ID, crearProveedor(t, servicio, "Otro").ID
	for _, c := range []struct{ fecha, proveedor, producto string }{
		{"2027-01-10", uno, "a"}, {"2027-01-20", otro, "a"}, {"2027-01-20", uno, "b"}, {"2027-02-01", uno, "a"},
	} {
		datos := compraValida(c.proveedor)
		datos.Fecha, datos.Lineas = dia(c.fecha), []NuevaLinea{{ProductoID: c.producto, Cantidad: 1, ValorUnitario: 1}}
		if _, err := servicio.RegistrarCompra(context.Background(), datos); err != nil {
			t.Fatal(err)
		}
	}
	for _, caso := range []struct {
		nombre  string
		filtro  store.FiltroCompras
		numeros []int64
	}{
		{"todas, de la más reciente a la más antigua", store.FiltroCompras{}, []int64{4, 3, 2, 1}},
		{"desde, incluido el día", store.FiltroCompras{Desde: puntero(dia("2027-01-20"))}, []int64{4, 3, 2}},
		{"hasta, incluido el día", store.FiltroCompras{Hasta: puntero(dia("2027-01-20"))}, []int64{3, 2, 1}},
		{"un solo día", store.FiltroCompras{Desde: puntero(dia("2027-01-10")), Hasta: puntero(dia("2027-01-10"))}, []int64{1}},
		{"proveedor", store.FiltroCompras{ProveedorID: otro}, []int64{2}},
		{"producto", store.FiltroCompras{ProductoID: "b"}, []int64{3}},
		{"el producto distingue mayúsculas", store.FiltroCompras{ProductoID: "B"}, nil},
		{"combinados", store.FiltroCompras{Desde: puntero(dia("2027-01-15")), ProveedorID: uno, ProductoID: "a"}, []int64{4}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			compras, err := servicio.ListarCompras(context.Background(), caso.filtro)
			if err != nil {
				t.Fatal(err)
			}
			var numeros []int64
			for _, compra := range compras {
				numeros = append(numeros, compra.Numero)
			}
			if !slices.Equal(numeros, caso.numeros) {
				t.Fatalf("llegaron %v, se esperaban %v", numeros, caso.numeros)
			}
		})
	}
	_, err := servicio.ListarCompras(context.Background(), store.FiltroCompras{Desde: puntero(dia("2027-01-02")), Hasta: puntero(dia("2027-01-01"))})
	exigirCampo(t, err, "hasta")
}

func TestCompraMuestraElNombreActualDelProveedor(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	proveedor := crearProveedor(t, servicio, "Antes")
	compra, err := servicio.RegistrarCompra(context.Background(), compraValida(proveedor.ID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = servicio.ActualizarProveedor(context.Background(), proveedor.ID, CambiosProveedor{Nombre: puntero("Después")}); err != nil {
		t.Fatal(err)
	}
	if compra, err = servicio.ObtenerCompra(context.Background(), compra.ID); err != nil || compra.ProveedorNombre != "Después" {
		t.Fatalf("nombre %q, error %v", compra.ProveedorNombre, err)
	}
	if _, err = servicio.ObtenerCompra(context.Background(), "x"); !errors.Is(err, store.ErrCompraNoExiste) {
		t.Fatalf("al leer una que no existe llegó %v", err)
	}
}
