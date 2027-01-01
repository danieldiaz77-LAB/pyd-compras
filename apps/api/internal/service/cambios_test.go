package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

func registrarValida(t *testing.T) (*Compras, store.Compra) {
	t.Helper()
	servicio := Nuevo(store.NuevaMemoria())
	datos := compraValida(crearProveedor(t, servicio, "Editorial").ID)
	datos.NumeroDocumento, datos.Ubicacion = "F-1", "bodega"
	compra, err := servicio.RegistrarCompra(context.Background(), datos)
	if err != nil {
		t.Fatal(err)
	}
	return servicio, compra
}

func TestCorregirCompra(t *testing.T) {
	linea := func(producto string, cantidad, valor, descuento int64, afecta bool) NuevaLinea {
		return NuevaLinea{ProductoID: producto, Cantidad: cantidad, ValorUnitario: valor, Descuento: descuento, AfectoIVA: afecta}
	}
	a, b := linea("a", 1, 11900, 0, true), linea("b", 2, 1000, 0, true)
	for _, caso := range []struct {
		nombre                   string
		cambios                  CambiosCompra
		campos                   []store.CampoCambiado
		unidades, total, costoTo int64
	}{
		{"sin cambios", CambiosCompra{}, nil, 3, 13900, 11681},
		{"los mismos valores", CambiosCompra{MedioPago: puntero("efectivo"), NumeroDocumento: puntero(" F-1 "), Lineas: []NuevaLinea{a, b}}, nil, 3, 13900, 11681},
		{"todos los datos", CambiosCompra{
			Fecha: puntero(dia("2027-02-01")), MedioPago: puntero("debito"), TipoDocumento: puntero("boleta"), NumeroDocumento: puntero("B-2"), Ubicacion: puntero("tienda"),
		}, []store.CampoCambiado{
			{Campo: "fecha", Antes: "2027-01-15", Despues: "2027-02-01"},
			{Campo: "medio_pago", Antes: "efectivo", Despues: "debito"},
			{Campo: "tipo_documento", Antes: "factura", Despues: "boleta"},
			{Campo: "numero_documento", Antes: "F-1", Despues: "B-2"},
			{Campo: "ubicacion", Antes: "bodega", Despues: "tienda"},
		}, 3, 13900, 13900},
		{"borrar el número", CambiosCompra{NumeroDocumento: puntero("")}, []store.CampoCambiado{{Campo: "numero_documento", Antes: "F-1"}}, 3, 13900, 11681},
		{"una línea", CambiosCompra{Lineas: []NuevaLinea{linea("a", 2, 11900, 10, false), b}}, []store.CampoCambiado{
			{Campo: "lineas[0].cantidad", Antes: "1", Despues: "2"},
			{Campo: "lineas[0].descuento", Antes: "0", Despues: "10"},
			{Campo: "lineas[0].afecto_iva", Antes: "true", Despues: "false"},
		}, 4, 23420, 23101},
		{"quitar una línea", CambiosCompra{Lineas: []NuevaLinea{a}}, []store.CampoCambiado{
			{Campo: "lineas[1].producto_id", Antes: "b"}, {Campo: "lineas[1].cantidad", Antes: "2"}, {Campo: "lineas[1].valor_unitario", Antes: "1000"},
			{Campo: "lineas[1].descuento", Antes: "0"}, {Campo: "lineas[1].afecto_iva", Antes: "true"},
		}, 1, 11900, 10000},
		{"agregar una línea", CambiosCompra{Lineas: []NuevaLinea{a, b, linea("c", 1, 500, 0, false)}}, []store.CampoCambiado{
			{Campo: "lineas[2].producto_id", Despues: "c"}, {Campo: "lineas[2].cantidad", Despues: "1"}, {Campo: "lineas[2].valor_unitario", Despues: "500"},
			{Campo: "lineas[2].descuento", Despues: "0"}, {Campo: "lineas[2].afecto_iva", Despues: "false"},
		}, 4, 14400, 12181},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio, antes := registrarValida(t)
			if _, err := servicio.CorregirCompra(context.Background(), antes.ID, "ana", caso.cambios); err != nil {
				t.Fatal(err)
			}
			compra, err := servicio.ObtenerCompra(context.Background(), antes.ID)
			if err != nil {
				t.Fatal(err)
			}
			if compra.Unidades != caso.unidades || compra.Total != caso.total || compra.CostoTotal != caso.costoTo || compra.CostoTotal+compra.IVA != compra.Total {
				t.Errorf("montos sin recalcular: %+v", compra)
			}
			if compra.Numero != antes.Numero || !compra.CreadoEn.Equal(antes.CreadoEn) || compra.Estado != estadoVigente {
				t.Errorf("cambió un dato fijo: %+v", compra)
			}
			if caso.campos == nil {
				if len(compra.Cambios) != 0 {
					t.Errorf("dejó registro sin cambiar nada: %+v", compra.Cambios)
				}
				return
			}
			if len(compra.Cambios) != 1 {
				t.Fatalf("se esperaba un cambio: %+v", compra.Cambios)
			}
			cambio := compra.Cambios[0]
			if cambio.Tipo != "correccion" || cambio.UsuarioID != "ana" || cambio.Fecha.Before(antes.CreadoEn) || !slices.Equal(cambio.Campos, caso.campos) {
				t.Errorf("quedó registrado %+v", cambio)
			}
		})
	}
}

func TestCorreccionRechazada(t *testing.T) {
	for _, caso := range []struct {
		nombre  string
		cambios CambiosCompra
		campo   string
	}{
		{"lista de productos vacía", CambiosCompra{Lineas: []NuevaLinea{}}, "lineas"},
		{"cantidad cero", CambiosCompra{MedioPago: puntero("debito"), Lineas: []NuevaLinea{{ProductoID: "a", ValorUnitario: 1}}}, "lineas[0].cantidad"},
		{"descuento sobre 100", CambiosCompra{Lineas: []NuevaLinea{{ProductoID: "a", Cantidad: 1, ValorUnitario: 1, Descuento: 101}}}, "lineas[0].descuento"},
		{"proveedor que no existe", CambiosCompra{MedioPago: puntero("debito"), ProveedorID: puntero("x")}, "proveedor_id"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio, antes := registrarValida(t)
			_, err := servicio.CorregirCompra(context.Background(), antes.ID, "ana", caso.cambios)
			exigirCampo(t, err, caso.campo)
			compra, _ := servicio.ObtenerCompra(context.Background(), antes.ID)
			if compra.MedioPago != antes.MedioPago || compra.Total != antes.Total || len(compra.Cambios) != 0 {
				t.Errorf("el rechazo cambió la compra: %+v", compra)
			}
		})
	}
}

func TestAnularCompra(t *testing.T) {
	ctx := context.Background()
	servicio, compra := registrarValida(t)
	if _, err := servicio.CorregirCompra(ctx, compra.ID, "ana", CambiosCompra{MedioPago: puntero("debito")}); err != nil {
		t.Fatal(err)
	}
	anulada, err := servicio.AnularCompra(ctx, compra.ID, "beto")
	if err != nil {
		t.Fatal(err)
	}
	if anulada.Estado != "anulada" || anulada.Total != compra.Total || len(anulada.Cambios) != 2 {
		t.Fatalf("quedó %+v", anulada)
	}
	cambio := anulada.Cambios[1]
	if cambio.Tipo != "anulacion" || cambio.UsuarioID != "beto" || !slices.Equal(cambio.Campos, []store.CampoCambiado{{Campo: "estado", Antes: "vigente", Despues: "anulada"}}) {
		t.Errorf("quedó registrado %+v", cambio)
	}

	if _, err := servicio.CorregirCompra(ctx, compra.ID, "ana", CambiosCompra{MedioPago: puntero("credito")}); !errors.Is(err, ErrCompraAnulada) {
		t.Errorf("al corregir una anulada llegó %v", err)
	}
	if _, err := servicio.AnularCompra(ctx, compra.ID, "ana"); !errors.Is(err, ErrCompraAnulada) {
		t.Errorf("al anular una anulada llegó %v", err)
	}
	if quedo, _ := servicio.ObtenerCompra(ctx, compra.ID); quedo.MedioPago != "debito" || len(quedo.Cambios) != 2 {
		t.Errorf("un rechazo cambió la compra anulada: %+v", quedo)
	}
}

func TestCambiarUnaCompraQueNoExiste(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	if _, err := servicio.CorregirCompra(context.Background(), "x", "ana", CambiosCompra{}); !errors.Is(err, store.ErrCompraNoExiste) {
		t.Errorf("al corregir llegó %v", err)
	}
	if _, err := servicio.AnularCompra(context.Background(), "x", "ana"); !errors.Is(err, store.ErrCompraNoExiste) {
		t.Errorf("al anular llegó %v", err)
	}
}

func TestTotalizarSoloSumaVigentes(t *testing.T) {
	servicio, primera := registrarValida(t)
	datos := compraValida(primera.ProveedorID)
	datos.TipoDocumento = documentoBoleta
	if _, err := servicio.RegistrarCompra(context.Background(), datos); err != nil {
		t.Fatal(err)
	}
	totales := func() (int, Totales) {
		compras, err := servicio.ListarCompras(context.Background(), store.FiltroCompras{})
		if err != nil {
			t.Fatal(err)
		}
		return len(compras), Totalizar(compras)
	}
	if cantidad, suma := totales(); cantidad != 2 || suma != (Totales{Unidades: 6, Total: 27800, IVA: 2219, CostoTotal: 25581}) {
		t.Errorf("antes de anular: %d compras, %+v", cantidad, suma)
	}
	if _, err := servicio.AnularCompra(context.Background(), primera.ID, "ana"); err != nil {
		t.Fatal(err)
	}
	if cantidad, suma := totales(); cantidad != 2 || suma != (Totales{Unidades: 3, Total: 13900, CostoTotal: 13900}) {
		t.Errorf("después de anular: %d compras, %+v", cantidad, suma)
	}
}
