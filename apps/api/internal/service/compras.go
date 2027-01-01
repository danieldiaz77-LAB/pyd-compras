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

// RegistrarCompra revisa los datos, calcula los montos y guarda la compra.
func (s *Compras) RegistrarCompra(ctx context.Context, datos NuevaCompra) (store.Compra, error) {
	if err := revisarCompra(datos); err != nil {
		return store.Compra{}, err
	}
	compra := store.Compra{
		ID:              nuevoID(),
		Fecha:           datos.Fecha,
		ProveedorID:     datos.ProveedorID,
		MedioPago:       datos.MedioPago,
		TipoDocumento:   datos.TipoDocumento,
		NumeroDocumento: strings.TrimSpace(datos.NumeroDocumento),
		Ubicacion:       datos.Ubicacion,
		CreadoEn:        time.Now().UTC(),
	}
	for _, linea := range datos.Lineas {
		compra.Lineas = append(compra.Lineas, store.Linea{
			ProductoID:    linea.ProductoID,
			Cantidad:      linea.Cantidad,
			ValorUnitario: linea.ValorUnitario,
			Descuento:     linea.Descuento,
			AfectoIVA:     linea.AfectoIVA,
		})
	}
	calcular(&compra)
	compra, err := s.store.RegistrarCompra(ctx, compra)
	if errors.Is(err, store.ErrProveedorNoExiste) {
		// Aquí el proveedor es un dato de la compra, no el recurso que se busca.
		return store.Compra{}, &ErrorCampo{Campo: "proveedor_id", Mensaje: "El proveedor no existe."}
	}
	return compra, err
}

// ListarCompras devuelve las compras que cumplen todos los filtros enviados.
func (s *Compras) ListarCompras(ctx context.Context, filtro store.FiltroCompras) ([]store.Compra, error) {
	if err := revisar(regla{
		filtro.Desde == nil || filtro.Hasta == nil || !filtro.Hasta.Before(*filtro.Desde),
		"hasta", "La fecha hasta no puede ser anterior a desde.",
	}); err != nil {
		return nil, err
	}
	return s.store.ListarCompras(ctx, filtro)
}

// ObtenerCompra devuelve una compra con sus líneas.
func (s *Compras) ObtenerCompra(ctx context.Context, id string) (store.Compra, error) {
	return s.store.ObtenerCompra(ctx, id)
}

func revisarCompra(datos NuevaCompra) error {
	reglas := []regla{
		{len(datos.Lineas) > 0, "lineas", "La compra debe tener al menos un producto."},
		{len(datos.Lineas) <= maximoLineas, "lineas", "La compra tiene demasiadas líneas."},
	}
	for i, linea := range datos.Lineas {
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
