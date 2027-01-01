package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/golang-jwt/jwt/v5"
)

func TestAutorizarSegunPermisoDeclarado(t *testing.T) {
	mux := http.NewServeMux()
	contrato := humago.New(mux, huma.DefaultConfig("prueba", "0"))
	contrato.UseMiddleware(autorizar(contrato))
	responder := func(context.Context, *struct{}) (*struct{}, error) { return nil, nil }
	huma.Register(contrato, huma.Operation{OperationID: "abierta", Method: http.MethodGet, Path: "/abierta"}, responder)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{OperationID: "operar", Method: http.MethodGet, Path: "/operar"}), responder)

	for _, caso := range []struct {
		nombre, ruta string
		acceso       *acceso
		esperado     int
	}{
		{"sin x-permiso no exige nada", "/abierta", nil, http.StatusNoContent},
		{"sin pasar por Proteger falla cerrada", "/operar", nil, http.StatusUnauthorized},
		{"token sin permisos", "/operar", &acceso{}, http.StatusForbidden},
		{"administrar no incluye operar", "/operar", &acceso{permisos: []string{permisoAdministrar}}, http.StatusForbidden},
		{"permiso correcto", "/operar", &acceso{permisos: []string{permisoConsultar, permisoOperar}}, http.StatusNoContent},
		{"autenticación apagada en dev", "/operar", &acceso{sinAutenticacion: true}, http.StatusNoContent},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, caso.ruta, nil)
			if caso.acceso != nil {
				peticion = conAcceso(peticion, *caso.acceso)
			}
			respuesta := httptest.NewRecorder()
			mux.ServeHTTP(respuesta, peticion)
			if respuesta.Code != caso.esperado {
				t.Fatalf("esperado %d, recibido %d: %s", caso.esperado, respuesta.Code, respuesta.Body)
			}
		})
	}
}

// El camino completo: los permisos viajan en un JWT firmado, Proteger los lee y
// autorizar decide con ellos.
func TestPermisosDelTokenLleganAAutorizar(t *testing.T) {
	publica, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	contrato := humago.New(mux, huma.DefaultConfig("prueba", "0"))
	contrato.UseMiddleware(autorizar(contrato))
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{OperationID: "operar", Method: http.MethodGet, Path: "/operar"}),
		func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	protegido, err := Proteger(t.Context(), servidorJWKS(t, publica).URL, mux)
	if err != nil {
		t.Fatal(err)
	}

	for _, caso := range []struct {
		nombre   string
		permisos any
		esperado int
	}{
		{"con el permiso", []string{permisoOperar}, http.StatusNoContent},
		{"con otro permiso", []string{permisoConsultar}, http.StatusForbidden},
		{"sin el claim", nil, http.StatusForbidden},
		{"claim que no es una lista", 7, http.StatusUnauthorized},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			datos := jwt.MapClaims{"sub": "usuario", "exp": time.Now().Add(time.Hour).Unix()}
			if caso.permisos != nil {
				datos["permisos"] = caso.permisos
			}
			peticion := httptest.NewRequest(http.MethodGet, "/operar", nil)
			peticion.AddCookie(&http.Cookie{Name: "sesion", Value: firmar(t, privada, datos)})
			respuesta := httptest.NewRecorder()
			protegido.ServeHTTP(respuesta, peticion)
			if respuesta.Code != caso.esperado {
				t.Fatalf("esperado %d, recibido %d: %s", caso.esperado, respuesta.Code, respuesta.Body)
			}
			if caso.esperado >= 400 && respuesta.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("content-type: %q", respuesta.Header().Get("Content-Type"))
			}
		})
	}
}

// Un cambio sin autor no se guarda: sin `sub`, o sin pasar por Proteger, es 401.
func TestAutorDeUnCambio(t *testing.T) {
	for _, caso := range []struct {
		nombre, esperado string
		acceso           *acceso
	}{
		{"con sesión", "usuario-1", &acceso{usuarioID: "usuario-1"}},
		{"sin autenticación, en dev y test", autorSinSesion, &acceso{sinAutenticacion: true}},
		{"sesión sin sub", "", &acceso{permisos: []string{permisoOperar}}},
		{"sub en blanco", "", &acceso{usuarioID: "  "}},
		{"sin pasar por Proteger", "", nil},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, "/", nil)
			if caso.acceso != nil {
				peticion = conAcceso(peticion, *caso.acceso)
			}
			quien, err := autor(peticion.Context())
			var estado huma.StatusError
			if quien != caso.esperado || (caso.esperado == "") != (errors.As(err, &estado) && estado.GetStatus() == http.StatusUnauthorized) {
				t.Fatalf("autor %q, error %v", quien, err)
			}
		})
	}
}
