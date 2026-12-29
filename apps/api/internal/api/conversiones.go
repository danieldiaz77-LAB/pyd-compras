package api

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// Los nombres de los campos distinguen mayúsculas. Sin esto Huma valida "nombre"
// pero deja pasar además "NOMBRE", y Go se queda con el último sin validar.
func init() { huma.ValidateStrictCasing = true }

// errorDeDominio traduce los errores del service y del store a RFC 9457. Lo que
// no se reconoce queda en el log y el cliente recibe un 500 sin detalles.
func errorDeDominio(err error) error {
	var deCampo *service.ErrorCampo
	switch {
	case errors.As(err, &deCampo):
		return errorDeCampo("body."+deCampo.Campo, deCampo.Mensaje)
	case errors.Is(err, store.ErrProveedorNoExiste):
		return huma.Error404NotFound("Proveedor no encontrado.")
	}
	slog.Error("error no esperado", "causa", err.Error())
	return huma.Error500InternalServerError("No se pudo completar la operación.")
}

func errorDeCampo(ubicacion, mensaje string) error {
	return huma.Error422UnprocessableEntity(mensaje, &huma.ErrorDetail{Location: ubicacion, Message: mensaje})
}

// ubicarCampoFaltante corrige el error de un campo obligatorio que no vino. Huma
// lo ubica en "body" y nombra el campo solo en el mensaje; aquí queda en
// "body.nombre", como el resto de los errores.
func ubicarCampoFaltante(_ huma.Context, _ string, respuesta any) (any, error) {
	if problema, esError := respuesta.(*huma.ErrorModel); esError {
		for _, detalle := range problema.Errors {
			var campo string
			if n, _ := fmt.Sscanf(detalle.Message, validation.MsgExpectedRequiredProperty, &campo); n == 1 {
				detalle.Location += "." + campo
			}
		}
	}
	return respuesta, nil
}

// normalizarID deja el UUID en minúsculas: en mayúsculas es el mismo.
func normalizarID(id string) string { return strings.ToLower(id) }

// convertir aplica una función a cada elemento. Siempre devuelve una lista,
// aunque esté vacía, para que el JSON lleve [] y no null.
func convertir[A, B any](origen []A, funcion func(A) B) []B {
	destino := make([]B, 0, len(origen))
	for _, elemento := range origen {
		destino = append(destino, funcion(elemento))
	}
	return destino
}
