// Package service contiene las reglas de negocio de proveedores y compras. No
// conoce HTTP ni SQL.
package service

import (
	"crypto/rand"
	"fmt"
)

// ErrorCampo es un dato que no cumple una regla, con el campo que hay que corregir.
type ErrorCampo struct {
	Campo   string
	Mensaje string
}

func (e *ErrorCampo) Error() string { return e.Campo + ": " + e.Mensaje }

// regla es una condición que debe cumplirse y el error si no se cumple.
type regla struct {
	cumple  bool
	campo   string
	mensaje string
}

// revisar devuelve el error de la primera regla que no se cumple.
func revisar(reglas ...regla) error {
	for _, r := range reglas {
		if !r.cumple {
			return &ErrorCampo{Campo: r.campo, Mensaje: r.mensaje}
		}
	}
	return nil
}

// nuevoID genera un UUID versión 4.
func nuevoID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand no devuelve error desde Go 1.24.
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
