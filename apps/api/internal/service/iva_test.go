package service

import (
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
	for _, caso := range []struct {
		nombre, documento           string
		lineas                      []store.Linea
		costos                      []int64
		unidades, total, costo, iva int64
	}{
		{"factura", documentoFactura, []store.Linea{{Cantidad: 2, ValorUnitario: 11900}}, []int64{10000}, 2, 23800, 20000, 3800},
		{"boleta", documentoBoleta, []store.Linea{{Cantidad: 2, ValorUnitario: 11900}}, []int64{11900}, 2, 23800, 23800, 0},
		{"factura que no suma igual por unidad", documentoFactura, []store.Linea{{Cantidad: 3, ValorUnitario: 1000}}, []int64{840}, 3, 3000, 2521, 479},
		{"factura con varias líneas", documentoFactura, []store.Linea{{Cantidad: 1, ValorUnitario: 1000}, {Cantidad: 5, ValorUnitario: 2000}}, []int64{840, 1681}, 6, 11000, 9244, 1756},
		{"boleta con varias líneas", documentoBoleta, []store.Linea{{Cantidad: 1, ValorUnitario: 1000}, {Cantidad: 5, ValorUnitario: 2000}}, []int64{1000, 2000}, 6, 11000, 11000, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			compra := store.Compra{TipoDocumento: caso.documento, Lineas: caso.lineas}
			calcular(&compra)
			for i, costo := range caso.costos {
				if linea := compra.Lineas[i]; linea.CostoUnitario != costo || linea.Total != linea.Cantidad*linea.ValorUnitario {
					t.Errorf("línea %d: %+v, costo esperado %d", i, linea, costo)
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
