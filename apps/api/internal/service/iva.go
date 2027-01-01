package service

import "github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"

// Tipos de documento de una compra.
const (
	documentoFactura = "factura"
	documentoBoleta  = "boleta"
)

// tasaIVA es el porcentaje de IVA en Chile.
const tasaIVA = 19

// dividir redondea al entero más cercano; justo en la mitad, sube. Usa solo
// enteros, para no perder precisión.
func dividir(numerador, divisor int64) int64 {
	return (2*numerador + divisor) / (2 * divisor)
}

// neto quita el IVA a un monto en pesos y redondea al peso más cercano.
func neto(monto int64) int64 { return dividir(100*monto, 100+tasaIVA) }

// calcular completa los montos de la compra: primero aplica el descuento,
// después la regla de IVA y al final redondea una sola vez. Solo se descuenta
// IVA en las líneas afectas de una factura.
//
// El costo total se obtiene de los totales de línea para que costo e IVA siempre
// sumen el total. Por eso puede diferir en unos pesos de sumar los costos
// unitarios.
func calcular(compra *store.Compra) {
	var conIVA int64
	compra.Unidades, compra.Total = 0, 0
	for i := range compra.Lineas {
		linea := &compra.Lineas[i]
		// Precio con descuento multiplicado por 100, para no redondear todavía.
		precio := linea.ValorUnitario * (100 - linea.Descuento)
		linea.Total = dividir(linea.Cantidad*precio, 100)
		linea.CostoUnitario = dividir(precio, 100)
		if compra.TipoDocumento == documentoFactura && linea.AfectoIVA {
			linea.CostoUnitario = dividir(precio, 100+tasaIVA)
			conIVA += linea.Total
		}
		compra.Unidades += linea.Cantidad
		compra.Total += linea.Total
	}
	compra.IVA = conIVA - neto(conIVA)
	compra.CostoTotal = compra.Total - compra.IVA
}
