package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

// Un error que nadie previó no debe contarle nada interno al cliente.
func TestErrorNoPrevistoNoMuestraDetalles(t *testing.T) {
	err := errorDeDominio(errors.New("clave secreta de la base"))
	var estado huma.StatusError
	if !errors.As(err, &estado) || estado.GetStatus() != http.StatusInternalServerError {
		t.Fatalf("se esperaba 500, llegó %v", err)
	}
	if strings.Contains(err.Error(), "secreta") {
		t.Fatalf("el error muestra el detalle interno: %v", err)
	}
}
