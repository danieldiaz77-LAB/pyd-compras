package api

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// Permisos del servicio, como los entrega Identidad en el claim `permisos`.
const (
	permisoConsultar   = "compras:consultar"
	permisoOperar      = "compras:operar"
	permisoAdministrar = "compras:administrar"
)

// extensionPermiso es el campo del contrato donde cada operación declara el
// permiso que exige.
const extensionPermiso = "x-permiso"

// conPermiso completa una operación con lo que el contrato debe decir del
// acceso: el permiso, las dos formas de enviar la sesión y los errores 401 y
// 403, más los otros que tenga la operación.
func conPermiso(permiso string, operacion huma.Operation, errores ...int) huma.Operation {
	operacion.Extensions = map[string]any{extensionPermiso: permiso}
	operacion.Security = []map[string][]string{{"sesion": {}}, {"bearer": {}}}
	operacion.Errors = append([]int{http.StatusUnauthorized, http.StatusForbidden}, errores...)
	return operacion
}

// autorSinSesion identifica los cambios hechos sin autenticación, que solo se
// permite en dev y test.
const autorSinSesion = "sin-sesion"

// autor devuelve el id del usuario que hace la petición (claim `sub`). Si la
// sesión no lo trae responde 401: no se guarda un cambio sin saber de quién es.
func autor(ctx context.Context) (string, error) {
	quien, _ := ctx.Value(claveAcceso{}).(acceso)
	if quien.sinAutenticacion {
		return autorSinSesion, nil
	}
	if strings.TrimSpace(quien.usuarioID) == "" {
		return "", huma.Error401Unauthorized("La sesión no identifica al usuario.")
	}
	return quien.usuarioID, nil
}

// autorizar compara el `x-permiso` de la operación con los permisos del token.
// Las operaciones que no lo declaran (salud) pasan. Falla cerrada: si Proteger
// no dejó el acceso en el contexto, responde 401.
func autorizar(contrato huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, siguiente func(huma.Context)) {
		permiso, _ := ctx.Operation().Extensions[extensionPermiso].(string)
		if permiso == "" {
			siguiente(ctx)
			return
		}
		quien, identificado := ctx.Context().Value(claveAcceso{}).(acceso)
		switch {
		case !identificado:
			_ = huma.WriteErr(contrato, ctx, http.StatusUnauthorized, "Sesión ausente o inválida")
		case !quien.sinAutenticacion && !slices.Contains(quien.permisos, permiso):
			_ = huma.WriteErr(contrato, ctx, http.StatusForbidden, "Sin permiso para esta operación")
		default:
			siguiente(ctx)
		}
	}
}
