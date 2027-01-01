package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// ErrCompraAnulada avisa que una compra anulada no admite más cambios.
var ErrCompraAnulada = errors.New("la compra está anulada")

// Tipos de cambio que se registran.
const (
	cambioCorreccion = "correccion"
	cambioAnulacion  = "anulacion"
)

// CambiosCompra son los datos de un PATCH. Un campo en nil no se cambia. Lineas
// reemplaza la lista completa y NumeroDocumento se borra si viene vacío.
type CambiosCompra struct {
	Fecha           *time.Time
	ProveedorID     *string
	MedioPago       *string
	TipoDocumento   *string
	NumeroDocumento *string
	Ubicacion       *string
	Lineas          []NuevaLinea
}

// CorregirCompra cambia los campos enviados, recalcula los montos y registra
// quién lo hizo. Si nada cambia, no deja registro.
func (s *Compras) CorregirCompra(ctx context.Context, id, usuarioID string, cambios CambiosCompra) (store.Compra, error) {
	compra, err := s.store.ActualizarCompra(ctx, id, func(anterior store.Compra) (store.Compra, error) {
		if anterior.Estado == estadoAnulada {
			return store.Compra{}, ErrCompraAnulada
		}
		compra := anterior
		// Copia las líneas: calcular las modifica y la compra guardada no debe cambiar.
		compra.Lineas = slices.Clone(anterior.Lineas)
		if cambios.Lineas != nil {
			compra.Lineas = lineasNuevas(cambios.Lineas)
		}
		if cambios.Fecha != nil {
			compra.Fecha = *cambios.Fecha
		}
		if cambios.NumeroDocumento != nil {
			compra.NumeroDocumento = strings.TrimSpace(*cambios.NumeroDocumento)
		}
		for _, dato := range []struct{ destino, nuevo *string }{
			{&compra.ProveedorID, cambios.ProveedorID},
			{&compra.MedioPago, cambios.MedioPago},
			{&compra.TipoDocumento, cambios.TipoDocumento},
			{&compra.Ubicacion, cambios.Ubicacion},
		} {
			if dato.nuevo != nil {
				*dato.destino = *dato.nuevo
			}
		}
		if err := revisarCompra(compra); err != nil {
			return store.Compra{}, err
		}
		campos := diferencias(datosComoTexto(anterior), datosComoTexto(compra))
		if len(campos) == 0 {
			return anterior, nil
		}
		calcular(&compra)
		return conCambio(compra, cambioCorreccion, usuarioID, campos), nil
	})
	return compra, proveedorComoCampo(err)
}

// AnularCompra la marca como anulada y registra quién lo hizo. No la borra.
func (s *Compras) AnularCompra(ctx context.Context, id, usuarioID string) (store.Compra, error) {
	return s.store.ActualizarCompra(ctx, id, func(compra store.Compra) (store.Compra, error) {
		if compra.Estado == estadoAnulada {
			return store.Compra{}, ErrCompraAnulada
		}
		campos := []store.CampoCambiado{{Campo: "estado", Antes: compra.Estado, Despues: estadoAnulada}}
		compra.Estado = estadoAnulada
		return conCambio(compra, cambioAnulacion, usuarioID, campos), nil
	})
}

// conCambio agrega el registro en una lista nueva, para no tocar la de quien ya
// leyó la compra.
func conCambio(compra store.Compra, tipo, usuarioID string, campos []store.CampoCambiado) store.Compra {
	compra.Cambios = append(slices.Clone(compra.Cambios), store.Cambio{
		Tipo:      tipo,
		UsuarioID: usuarioID,
		Fecha:     time.Now().UTC(),
		Campos:    campos,
	})
	return compra
}

// dato es un campo de la compra con su valor como texto.
type dato struct{ campo, valor string }

// datosComoTexto lista los datos que se ingresan, con los nombres del contrato.
// Deja fuera los montos, porque se calculan a partir de estos.
func datosComoTexto(compra store.Compra) []dato {
	datos := []dato{
		{"fecha", compra.Fecha.Format(time.DateOnly)},
		{"proveedor_id", compra.ProveedorID},
		{"medio_pago", compra.MedioPago},
		{"tipo_documento", compra.TipoDocumento},
		{"numero_documento", compra.NumeroDocumento},
		{"ubicacion", compra.Ubicacion},
	}
	for i, linea := range compra.Lineas {
		campo := fmt.Sprintf("lineas[%d].", i)
		datos = append(datos,
			dato{campo + "producto_id", linea.ProductoID},
			dato{campo + "cantidad", strconv.FormatInt(linea.Cantidad, 10)},
			dato{campo + "valor_unitario", strconv.FormatInt(linea.ValorUnitario, 10)},
			dato{campo + "descuento", strconv.FormatInt(linea.Descuento, 10)},
			dato{campo + "afecto_iva", strconv.FormatBool(linea.AfectoIVA)},
		)
	}
	return datos
}

// diferencias compara las dos listas por posición. Como la más larga solo agrega
// líneas al final, lo que sobra es una línea agregada o quitada.
func diferencias(antes, despues []dato) []store.CampoCambiado {
	var campos []store.CampoCambiado
	for i := range max(len(antes), len(despues)) {
		var cambio store.CampoCambiado
		if i < len(antes) {
			cambio.Campo, cambio.Antes = antes[i].campo, antes[i].valor
		}
		if i < len(despues) {
			cambio.Campo, cambio.Despues = despues[i].campo, despues[i].valor
		}
		if cambio.Antes != cambio.Despues {
			campos = append(campos, cambio)
		}
	}
	return campos
}
