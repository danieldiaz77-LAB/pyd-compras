package service

import (
	"slices"
	"testing"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

func TestNeto(t *testing.T) {
	for _, caso := range []struct {
		nombre          string
		monto, esperado int64
	}{
		{"ejemplo de RF-COM-03", 11900, 10000},
		{"840,34 baja", 1000, 840},
		{"2521,01 baja", 3000, 2521},
		{"1680,67 sube", 2000, 1681},
		{"0,84 sube a 1, nunca queda en 0", 1, 1},
		{"1,68 sube", 2, 2},
		{"el total más alto que acepta una compra", maximoLineas * maximaCantidad * maximoValor, 1_680_672_268_907_563},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if obtenido := neto(caso.monto); obtenido != caso.esperado {
				t.Fatalf("neto(%d) = %d, se esperaba %d", caso.monto, obtenido, caso.esperado)
			}
		})
	}
}

// El neto redondeado está a menos de medio peso del exacto. Si la diferencia
// llegara a ser justo medio peso, habría un empate por resolver.
func TestNetoEsElPesoMasCercano(t *testing.T) {
	for monto := int64(1); monto <= 100_000; monto++ {
		diferencia := 119*neto(monto) - 100*monto
		if 2*max(diferencia, -diferencia) >= 119 {
			t.Fatalf("neto(%d) = %d no es el peso más cercano", monto, neto(monto))
		}
	}
}

func TestCalcularCompra(t *testing.T) {
	afecta := func(cantidad, valor, descuento int64) store.Linea {
		return store.Linea{Cantidad: cantidad, ValorUnitario: valor, Descuento: descuento, AfectoIVA: true}
	}
	exenta := func(cantidad, valor, descuento int64) store.Linea {
		return store.Linea{Cantidad: cantidad, ValorUnitario: valor, Descuento: descuento}
	}
	for _, caso := range []struct {
		nombre, documento           string
		lineas                      []store.Linea
		totales, costos             []int64
		unidades, total, costo, iva int64
	}{
		{"factura", documentoFactura, []store.Linea{afecta(2, 11900, 0)}, []int64{23800}, []int64{10000}, 2, 23800, 20000, 3800},
		{"boleta", documentoBoleta, []store.Linea{afecta(2, 11900, 0)}, []int64{23800}, []int64{11900}, 2, 23800, 23800, 0},
		{"factura que no suma igual por unidad", documentoFactura, []store.Linea{afecta(3, 1000, 0)}, []int64{3000}, []int64{840}, 3, 3000, 2521, 479},
		{"factura con varias líneas", documentoFactura, []store.Linea{afecta(1, 1000, 0), afecta(5, 2000, 0)}, []int64{1000, 10000}, []int64{840, 1681}, 6, 11000, 9244, 1756},
		{"boleta con varias líneas", documentoBoleta, []store.Linea{afecta(1, 1000, 0), afecta(5, 2000, 0)}, []int64{1000, 10000}, []int64{1000, 2000}, 6, 11000, 11000, 0},

		{"factura con 10 % de descuento", documentoFactura, []store.Linea{afecta(2, 11900, 10)}, []int64{21420}, []int64{9000}, 2, 21420, 18000, 3420},
		{"boleta con 10 % de descuento", documentoBoleta, []store.Linea{afecta(2, 11900, 10)}, []int64{21420}, []int64{10710}, 2, 21420, 21420, 0},
		// 1.990 menos 15 % es 1.691,5: la línea son 5.074,5 y no 3 × 1.692 = 5.076.
		{"el total se redondea una vez, no por unidad", documentoBoleta, []store.Linea{afecta(3, 1990, 15)}, []int64{5075}, []int64{1692}, 3, 5075, 5075, 0},
		// 15 menos 10 % es 13,5 y sin IVA 11,34. Si se redondeara antes a 14, daría 12.
		{"el descuento no se redondea antes del IVA", documentoFactura, []store.Linea{afecta(1, 15, 10)}, []int64{14}, []int64{11}, 1, 14, 12, 2},
		{"descuento de 100 %", documentoFactura, []store.Linea{afecta(2, 11900, 100)}, []int64{0}, []int64{0}, 2, 0, 0, 0},

		{"factura exenta", documentoFactura, []store.Linea{exenta(2, 11900, 0)}, []int64{23800}, []int64{11900}, 2, 23800, 23800, 0},
		{"factura exenta con descuento", documentoFactura, []store.Linea{exenta(2, 11900, 10)}, []int64{21420}, []int64{10710}, 2, 21420, 21420, 0},
		{"boleta exenta", documentoBoleta, []store.Linea{exenta(2, 11900, 0)}, []int64{23800}, []int64{11900}, 2, 23800, 23800, 0},
		{"factura con una línea afecta y otra exenta", documentoFactura, []store.Linea{afecta(1, 11900, 0), exenta(1, 5000, 0)}, []int64{11900, 5000}, []int64{10000, 5000}, 2, 16900, 15000, 1900},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			compra := store.Compra{TipoDocumento: caso.documento, Lineas: caso.lineas}
			calcular(&compra)
			for i, linea := range compra.Lineas {
				if linea.CostoUnitario != caso.costos[i] || linea.Total != caso.totales[i] {
					t.Errorf("línea %d: %+v, se esperaba costo %d y total %d", i, linea, caso.costos[i], caso.totales[i])
				}
			}
			if compra.Unidades != caso.unidades || compra.Total != caso.total || compra.CostoTotal != caso.costo || compra.IVA != caso.iva {
				t.Errorf("unidades %d, total %d, costo %d, IVA %d", compra.Unidades, compra.Total, compra.CostoTotal, compra.IVA)
			}
			if compra.CostoTotal+compra.IVA != compra.Total {
				t.Error("costo e IVA no suman el total")
			}
		})
	}
}

// El total más alto que acepta una compra no desborda el entero.
func TestCalcularCompraEnLosMaximos(t *testing.T) {
	linea := store.Linea{Cantidad: maximaCantidad, ValorUnitario: maximoValor, AfectoIVA: true}
	compra := store.Compra{TipoDocumento: documentoFactura, Lineas: slices.Repeat([]store.Linea{linea}, maximoLineas)}
	calcular(&compra)
	if compra.Total != 2_000_000_000_000_000 || compra.CostoTotal != 1_680_672_268_907_563 {
		t.Fatalf("total %d, costo %d", compra.Total, compra.CostoTotal)
	}
}
