package service

import "github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"

// Tipos de documento de una compra.
const (
	documentoFactura = "factura"
	documentoBoleta  = "boleta"
)

// tasaIVA es el porcentaje de IVA en Chile.
const tasaIVA = 19

// neto quita el IVA a un monto en pesos y redondea al peso más cercano. Usa solo
// enteros: es monto*100/119 más medio peso. El resultado nunca cae justo en medio
// peso, porque 200*monto es par y 119 por un impar es impar.
func neto(monto int64) int64 {
	const divisor = 100 + tasaIVA
	return (2*100*monto + divisor) / (2 * divisor)
}

// calcular completa los montos de la compra. Con factura, los valores vienen con
// IVA y el costo es el neto; con boleta, el costo es el valor pagado.
//
// El costo total se obtiene del total de la compra, con un solo redondeo, para
// que costo e IVA siempre sumen el total. Por eso puede diferir en unos pesos de
// sumar los costos unitarios.
func calcular(compra *store.Compra) {
	compra.Unidades, compra.Total = 0, 0
	for i := range compra.Lineas {
		linea := &compra.Lineas[i]
		linea.Total = linea.Cantidad * linea.ValorUnitario
		linea.CostoUnitario = linea.ValorUnitario
		if compra.TipoDocumento == documentoFactura {
			linea.CostoUnitario = neto(linea.ValorUnitario)
		}
		compra.Unidades += linea.Cantidad
		compra.Total += linea.Total
	}
	compra.CostoTotal = compra.Total
	if compra.TipoDocumento == documentoFactura {
		compra.CostoTotal = neto(compra.Total)
	}
	compra.IVA = compra.Total - compra.CostoTotal
}
