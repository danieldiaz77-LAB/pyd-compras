package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// manejadores traduce entre HTTP y el servicio. No decide reglas del negocio.
type manejadores struct {
	servicio *service.Compras
}

// Proveedor es la respuesta de las operaciones de proveedores.
type Proveedor struct {
	ID            string    `json:"id" format:"uuid" doc:"Identificador del proveedor." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	Nombre        string    `json:"nombre" doc:"Nombre del proveedor." example:"Distribuidora de Ejemplo"`
	Tipo          string    `json:"tipo" enum:"fijo,ocasional" doc:"Si se le compra de forma habitual o de vez en cuando." example:"fijo"`
	RUT           string    `json:"rut,omitempty" doc:"RUT sin puntos y con guion. No viene si no se conoce." example:"11111111-1"`
	Direccion     string    `json:"direccion,omitempty" doc:"Dirección del proveedor. No viene si no se conoce." example:"Calle Ficticia 123"`
	CreadoEn      time.Time `json:"creado_en" doc:"Cuándo se creó."`
	ActualizadoEn time.Time `json:"actualizado_en" doc:"Cuándo se editó por última vez."`
}

type CrearProveedorBody struct {
	Nombre    string `json:"nombre" minLength:"1" maxLength:"200" doc:"Nombre del proveedor. Se puede repetir." example:"Distribuidora de Ejemplo"`
	Tipo      string `json:"tipo" enum:"fijo,ocasional" doc:"Si se le compra de forma habitual o de vez en cuando." example:"fijo"`
	RUT       string `json:"rut,omitempty" maxLength:"20" doc:"RUT con guion, con o sin puntos. Es opcional y no se puede repetir." example:"11111111-1"`
	Direccion string `json:"direccion,omitempty" maxLength:"300" doc:"Dirección del proveedor. Es opcional." example:"Calle Ficticia 123"`
}

// ActualizarProveedorBody usa punteros para distinguir un campo que no se envió.
type ActualizarProveedorBody struct {
	Nombre    *string `json:"nombre,omitempty" minLength:"1" maxLength:"200" doc:"Nuevo nombre." example:"Distribuidora de Ejemplo"`
	Tipo      *string `json:"tipo,omitempty" enum:"fijo,ocasional" doc:"Nuevo tipo." example:"ocasional"`
	RUT       *string `json:"rut,omitempty" maxLength:"20" doc:"Nuevo RUT. Vacío lo borra." example:"11111111-1"`
	Direccion *string `json:"direccion,omitempty" maxLength:"300" doc:"Nueva dirección. Vacía la borra." example:"Calle Ficticia 123"`
}

// ProveedorRuta es el {id} que comparten las rutas de un proveedor.
type ProveedorRuta struct {
	ID string `path:"id" format:"uuid" minLength:"36" maxLength:"36" doc:"Identificador del proveedor."`
}

type CrearProveedorInput struct {
	Body CrearProveedorBody
}

type CrearProveedorOutput struct {
	Location string `header:"Location" doc:"Ruta del proveedor creado."`
	Body     Proveedor
}

type ListarProveedoresBody struct {
	Proveedores []Proveedor `json:"proveedores" nullable:"false" doc:"Proveedores, ordenados por nombre."`
	Total       int         `json:"total" doc:"Cantidad de proveedores." example:"1"`
}

type ListarProveedoresOutput struct {
	Body ListarProveedoresBody
}

type ActualizarProveedorInput struct {
	ProveedorRuta
	Body ActualizarProveedorBody
}

type ProveedorOutput struct {
	Body Proveedor
}

func (m *manejadores) registrarProveedores(contrato huma.API) {
	etiquetas := []string{"proveedores"}
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "listar-proveedores",
		Method:      http.MethodGet,
		Path:        "/api/proveedores",
		Summary:     "Lista los proveedores",
		Description: "Devuelve todos los proveedores, ordenados por nombre.",
		Tags:        etiquetas,
	}), m.listarProveedores)
	huma.Register(contrato, conPermiso(permisoAdministrar, huma.Operation{
		OperationID:   "crear-proveedor",
		Method:        http.MethodPost,
		Path:          "/api/proveedores",
		Summary:       "Crea un proveedor",
		Description:   "Crea un proveedor con su nombre y tipo. El RUT y la dirección son opcionales. El nombre se puede repetir; el RUT no.",
		Tags:          etiquetas,
		DefaultStatus: http.StatusCreated,
	}, http.StatusConflict), m.crearProveedor)
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "obtener-proveedor",
		Method:      http.MethodGet,
		Path:        "/api/proveedores/{id}",
		Summary:     "Obtiene un proveedor",
		Description: "Devuelve un proveedor por su identificador.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.obtenerProveedor)
	huma.Register(contrato, conPermiso(permisoAdministrar, huma.Operation{
		OperationID: "actualizar-proveedor",
		Method:      http.MethodPatch,
		Path:        "/api/proveedores/{id}",
		Summary:     "Edita un proveedor",
		Description: "Cambia solo los campos enviados.",
		Tags:        etiquetas,
	}, http.StatusNotFound, http.StatusConflict), m.actualizarProveedor)
}

func (m *manejadores) listarProveedores(ctx context.Context, _ *struct{}) (*ListarProveedoresOutput, error) {
	proveedores, err := m.servicio.ListarProveedores(ctx)
	if err != nil {
		return nil, errorDeDominio(err)
	}
	lista := convertir(proveedores, proveedorDesdeDominio)
	return &ListarProveedoresOutput{Body: ListarProveedoresBody{Proveedores: lista, Total: len(lista)}}, nil
}

func (m *manejadores) crearProveedor(ctx context.Context, entrada *CrearProveedorInput) (*CrearProveedorOutput, error) {
	proveedor, err := m.servicio.CrearProveedor(ctx, service.NuevoProveedor(entrada.Body))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &CrearProveedorOutput{Location: "/api/proveedores/" + proveedor.ID, Body: proveedorDesdeDominio(proveedor)}, nil
}

func (m *manejadores) obtenerProveedor(ctx context.Context, entrada *ProveedorRuta) (*ProveedorOutput, error) {
	proveedor, err := m.servicio.ObtenerProveedor(ctx, normalizarID(entrada.ID))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &ProveedorOutput{Body: proveedorDesdeDominio(proveedor)}, nil
}

func (m *manejadores) actualizarProveedor(ctx context.Context, entrada *ActualizarProveedorInput) (*ProveedorOutput, error) {
	proveedor, err := m.servicio.ActualizarProveedor(ctx, normalizarID(entrada.ID), service.CambiosProveedor(entrada.Body))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &ProveedorOutput{Body: proveedorDesdeDominio(proveedor)}, nil
}

func proveedorDesdeDominio(p store.Proveedor) Proveedor {
	return Proveedor(p)
}
