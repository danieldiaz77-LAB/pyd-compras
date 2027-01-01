package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// Límites de una compra. Con ellos el total más alto cabe en un entero que
// JavaScript guarda sin perder precisión.
const (
	maximoLineas   = 200
	maximaCantidad = 100_000
	maximoValor    = 100_000_000
)

// NuevaCompra son los datos para registrar una compra. El medio de pago, el tipo
// de documento y la ubicación los limita el contrato con su lista de valores.
// NumeroDocumento y Ubicacion son opcionales: si faltan, quedan vacíos.
type NuevaCompra struct {
	Fecha           time.Time
	ProveedorID     string
	MedioPago       string
	TipoDocumento   string
	NumeroDocumento string
	Ubicacion       string
	Lineas          []NuevaLinea
}

// NuevaLinea es un producto comprado. ValorUnitario es el precio antes del
// descuento; con factura, incluye IVA si la línea es afecta.
type NuevaLinea struct {
	ProductoID    string
	Cantidad      int64
	ValorUnitario int64
	Descuento     int64
	AfectoIVA     bool
}

// Estados de una compra.
const (
	estadoVigente = "vigente"
	estadoAnulada = "anulada"
)

// RegistrarCompra revisa los datos, calcula los montos y guarda la compra.
func (s *Compras) RegistrarCompra(ctx context.Context, datos NuevaCompra) (store.Compra, error) {
	compra := store.Compra{
		ID:              nuevoID(),
		Fecha:           datos.Fecha,
		ProveedorID:     datos.ProveedorID,
		MedioPago:       datos.MedioPago,
		TipoDocumento:   datos.TipoDocumento,
		NumeroDocumento: strings.TrimSpace(datos.NumeroDocumento),
		Ubicacion:       datos.Ubicacion,
		Lineas:          lineasNuevas(datos.Lineas),
		Estado:          estadoVigente,
		CreadoEn:        time.Now().UTC(),
	}
	if err := revisarCompra(compra); err != nil {
		return store.Compra{}, err
	}
	calcular(&compra)
	compra, err := s.store.RegistrarCompra(ctx, compra)
	return compra, proveedorComoCampo(err)
}

func lineasNuevas(datos []NuevaLinea) []store.Linea {
	lineas := make([]store.Linea, 0, len(datos))
	for _, linea := range datos {
		lineas = append(lineas, store.Linea{
			ProductoID:    linea.ProductoID,
			Cantidad:      linea.Cantidad,
			ValorUnitario: linea.ValorUnitario,
			Descuento:     linea.Descuento,
			AfectoIVA:     linea.AfectoIVA,
		})
	}
	return lineas
}

// proveedorComoCampo cambia el error de un proveedor que no existe: en una
// compra es un dato por corregir, no el recurso que se busca.
func proveedorComoCampo(err error) error {
	if errors.Is(err, store.ErrProveedorNoExiste) {
		return &ErrorCampo{Campo: "proveedor_id", Mensaje: "El proveedor no existe."}
	}
	return err
}

// ListarCompras devuelve las compras que cumplen todos los filtros enviados,
// también las anuladas.
func (s *Compras) ListarCompras(ctx context.Context, filtro store.FiltroCompras) ([]store.Compra, error) {
	if err := revisar(regla{
		filtro.Desde == nil || filtro.Hasta == nil || !filtro.Hasta.Before(*filtro.Desde),
		"hasta", "La fecha hasta no puede ser anterior a desde.",
	}); err != nil {
		return nil, err
	}
	return s.store.ListarCompras(ctx, filtro)
}

// Totales es la suma de varias compras, en pesos.
type Totales struct {
	Unidades   int64
	Total      int64
	IVA        int64
	CostoTotal int64
}

// Totalizar suma solo las compras vigentes: una anulada no cuenta.
func Totalizar(compras []store.Compra) Totales {
	var totales Totales
	for _, compra := range compras {
		if compra.Estado != estadoVigente {
			continue
		}
		totales.Unidades += compra.Unidades
		totales.Total += compra.Total
		totales.IVA += compra.IVA
		totales.CostoTotal += compra.CostoTotal
	}
	return totales
}

// ObtenerCompra devuelve una compra con sus líneas.
func (s *Compras) ObtenerCompra(ctx context.Context, id string) (store.Compra, error) {
	return s.store.ObtenerCompra(ctx, id)
}

func revisarCompra(compra store.Compra) error {
	reglas := []regla{
		{len(compra.Lineas) > 0, "lineas", "La compra debe tener al menos un producto."},
		{len(compra.Lineas) <= maximoLineas, "lineas", "La compra tiene demasiadas líneas."},
	}
	for i, linea := range compra.Lineas {
		campo := fmt.Sprintf("lineas[%d].", i)
		reglas = append(reglas,
			regla{linea.ProductoID != "", campo + "producto_id", "Falta el producto."},
			regla{linea.Cantidad > 0, campo + "cantidad", "La cantidad debe ser mayor que cero."},
			regla{linea.Cantidad <= maximaCantidad, campo + "cantidad", "La cantidad es demasiado alta."},
			regla{linea.ValorUnitario > 0, campo + "valor_unitario", "El valor unitario debe ser mayor que cero."},
			regla{linea.ValorUnitario <= maximoValor, campo + "valor_unitario", "El valor unitario es demasiado alto."},
			regla{linea.Descuento >= 0 && linea.Descuento <= 100, campo + "descuento", "El descuento debe estar entre 0 y 100."},
		)
	}
	return revisar(reglas...)
}
