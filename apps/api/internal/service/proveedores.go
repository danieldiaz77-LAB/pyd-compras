package service

import (
	"context"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// Compras aplica las reglas del negocio sobre un Store.
type Compras struct {
	store store.Store
}

// Nuevo crea el servicio sobre el almacén dado.
func Nuevo(almacen store.Store) *Compras {
	return &Compras{store: almacen}
}

// NuevoProveedor son los datos para crear un proveedor. El tipo lo limita el
// contrato con su lista de valores.
type NuevoProveedor struct {
	Nombre string
	Tipo   string
}

// CambiosProveedor son los datos de un PATCH. Un campo en nil no se cambia.
type CambiosProveedor struct {
	Nombre *string
	Tipo   *string
}

// CrearProveedor guarda un proveedor nuevo. El nombre se puede repetir.
func (s *Compras) CrearProveedor(ctx context.Context, datos NuevoProveedor) (store.Proveedor, error) {
	ahora := time.Now().UTC()
	proveedor := store.Proveedor{
		ID:            nuevoID(),
		Nombre:        strings.TrimSpace(datos.Nombre),
		Tipo:          datos.Tipo,
		CreadoEn:      ahora,
		ActualizadoEn: ahora,
	}
	if err := revisarProveedor(proveedor); err != nil {
		return store.Proveedor{}, err
	}
	return proveedor, s.store.CrearProveedor(ctx, proveedor)
}

// ListarProveedores devuelve todos los proveedores, ordenados por nombre.
func (s *Compras) ListarProveedores(ctx context.Context) ([]store.Proveedor, error) {
	return s.store.ListarProveedores(ctx)
}

// ObtenerProveedor devuelve un proveedor por su identificador.
func (s *Compras) ObtenerProveedor(ctx context.Context, id string) (store.Proveedor, error) {
	return s.store.ObtenerProveedor(ctx, id)
}

// ActualizarProveedor cambia solo los campos enviados.
func (s *Compras) ActualizarProveedor(ctx context.Context, id string, cambios CambiosProveedor) (store.Proveedor, error) {
	return s.store.ActualizarProveedor(ctx, id, func(proveedor store.Proveedor) (store.Proveedor, error) {
		if cambios.Nombre != nil {
			proveedor.Nombre = strings.TrimSpace(*cambios.Nombre)
		}
		if cambios.Tipo != nil {
			proveedor.Tipo = *cambios.Tipo
		}
		proveedor.ActualizadoEn = time.Now().UTC()
		return proveedor, revisarProveedor(proveedor)
	})
}

func revisarProveedor(proveedor store.Proveedor) error {
	return revisar(regla{proveedor.Nombre != "", "nombre", "El nombre no puede estar vacío."})
}
