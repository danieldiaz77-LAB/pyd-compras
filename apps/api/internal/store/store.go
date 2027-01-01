// Package store guarda y lee proveedores y compras. No tiene reglas de negocio:
// cuando una escritura depende de una regla, la recibe como función y la ejecuta
// sin que nadie más escriba mientras tanto.
package store

import (
	"context"
	"errors"
	"time"
)

// Proveedor es a quien se le compra. El nombre se puede repetir; el RUT no. RUT y
// Direccion quedan vacíos si no se conocen.
type Proveedor struct {
	ID            string
	Nombre        string
	Tipo          string
	RUT           string
	Direccion     string
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// Linea es un producto de una compra. Los montos van en pesos y Descuento es un
// porcentaje entero. El producto pertenece al servicio de Productos y su id se
// guarda tal como llega.
type Linea struct {
	ProductoID    string
	Cantidad      int64
	ValorUnitario int64
	Descuento     int64
	AfectoIVA     bool
	CostoUnitario int64
	Total         int64
}

// Compra es una compra registrada, con sus montos ya calculados. Fecha es un día,
// sin hora. Ubicacion y NumeroDocumento quedan vacíos si no se informaron.
type Compra struct {
	ID              string
	Numero          int64
	Fecha           time.Time
	ProveedorID     string
	MedioPago       string
	TipoDocumento   string
	NumeroDocumento string
	Ubicacion       string
	Lineas          []Linea
	Unidades        int64
	Total           int64
	IVA             int64
	CostoTotal      int64
	Estado          string
	CreadoEn        time.Time

	// Cambios son las correcciones y la anulación, de la más antigua a la más
	// reciente. Solo se agregan; nunca se editan ni se borran.
	Cambios []Cambio

	// ProveedorNombre es el nombre actual del proveedor. Lo completa el store al
	// leer; no se guarda con la compra.
	ProveedorNombre string
}

// Cambio dice quién cambió una compra, cuándo y qué.
type Cambio struct {
	Tipo      string
	UsuarioID string
	Fecha     time.Time
	Campos    []CampoCambiado
}

// CampoCambiado es un dato antes y después del cambio, como texto. Vacío
// significa que no tenía valor.
type CampoCambiado struct {
	Campo   string
	Antes   string
	Despues string
}

// FiltroCompras limita el listado. Un campo vacío no filtra; los demás se
// combinan. Desde y Hasta incluyen el día indicado.
type FiltroCompras struct {
	Desde       *time.Time
	Hasta       *time.Time
	ProveedorID string
	ProductoID  string
}

// Errores que el store informa al service.
var (
	ErrProveedorNoExiste = errors.New("el proveedor no existe")
	ErrCompraNoExiste    = errors.New("la compra no existe")
	ErrRUTRepetido       = errors.New("el RUT ya está registrado")
)

// Store es todo lo que el service necesita para guardar y leer. Memoria lo
// implementa en este PR; PostgreSQL la reemplaza en el siguiente.
type Store interface {
	// CrearProveedor responde ErrRUTRepetido si otro proveedor tiene el mismo RUT.
	CrearProveedor(ctx context.Context, proveedor Proveedor) error
	// ListarProveedores los devuelve ordenados por nombre.
	ListarProveedores(ctx context.Context) ([]Proveedor, error)
	ObtenerProveedor(ctx context.Context, id string) (Proveedor, error)
	// ActualizarProveedor guarda lo que devuelve cambiar. Si cambiar falla, el
	// proveedor queda como estaba. Responde ErrRUTRepetido igual que al crear.
	ActualizarProveedor(ctx context.Context, id string, cambiar func(Proveedor) (Proveedor, error)) (Proveedor, error)

	// RegistrarCompra guarda la compra y le asigna el número siguiente, sin
	// repetirlo. Responde ErrProveedorNoExiste si el proveedor no está.
	RegistrarCompra(ctx context.Context, compra Compra) (Compra, error)
	// ActualizarCompra guarda lo que devuelve cambiar, con su registro de cambios.
	// Si cambiar falla o el proveedor nuevo no existe, la compra queda como estaba.
	ActualizarCompra(ctx context.Context, id string, cambiar func(Compra) (Compra, error)) (Compra, error)
	// ListarCompras las devuelve de la más reciente a la más antigua.
	ListarCompras(ctx context.Context, filtro FiltroCompras) ([]Compra, error)
	ObtenerCompra(ctx context.Context, id string) (Compra, error)
}
