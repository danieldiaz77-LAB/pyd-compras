// Package store guarda y lee proveedores y compras. No tiene reglas de negocio:
// cuando una escritura depende de una regla, la recibe como función y la ejecuta
// sin que nadie más escriba mientras tanto.
package store

import (
	"context"
	"errors"
	"time"
)

// Proveedor es a quien se le compra. El nombre se puede repetir.
type Proveedor struct {
	ID            string
	Nombre        string
	Tipo          string
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// ErrProveedorNoExiste indica que no hay un proveedor con ese identificador.
var ErrProveedorNoExiste = errors.New("el proveedor no existe")

// Store es todo lo que el service necesita para guardar y leer. Memoria lo
// implementa en este PR; PostgreSQL la reemplaza en el siguiente.
type Store interface {
	CrearProveedor(ctx context.Context, proveedor Proveedor) error
	// ListarProveedores los devuelve ordenados por nombre.
	ListarProveedores(ctx context.Context) ([]Proveedor, error)
	ObtenerProveedor(ctx context.Context, id string) (Proveedor, error)
	// ActualizarProveedor guarda lo que devuelve cambiar. Si cambiar falla, el
	// proveedor queda como estaba.
	ActualizarProveedor(ctx context.Context, id string, cambiar func(Proveedor) (Proveedor, error)) (Proveedor, error)
}
