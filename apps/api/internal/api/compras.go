package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

// CompraResumen es una compra en el listado, sin sus líneas.
type CompraResumen struct {
	ID              string `json:"id" format:"uuid" doc:"Identificador de la compra." example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	Numero          int64  `json:"numero" doc:"Número correlativo, para mostrar a las personas." example:"1"`
	Fecha           string `json:"fecha" format:"date" doc:"Día de la compra." example:"2027-01-15"`
	ProveedorID     string `json:"proveedor_id" format:"uuid" doc:"Proveedor de la compra." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	ProveedorNombre string `json:"proveedor_nombre" doc:"Nombre actual del proveedor." example:"Distribuidora de Ejemplo"`
	MedioPago       string `json:"medio_pago" enum:"transferencia,efectivo,debito,credito" doc:"Cómo se pagó." example:"transferencia"`
	TipoDocumento   string `json:"tipo_documento" enum:"factura,boleta" doc:"Documento que entregó el proveedor." example:"factura"`
	NumeroDocumento string `json:"numero_documento,omitempty" doc:"Número de la factura o boleta. No viene si no se informó." example:"F-1234"`
	Ubicacion       string `json:"ubicacion,omitempty" enum:"bodega,tienda,tienda_movil" doc:"Dónde ingresaron los productos. No viene si no se informó." example:"bodega"`
	Unidades        int64  `json:"unidades" doc:"Suma de las cantidades." example:"3"`
	Total           int64  `json:"total" doc:"Total pagado, en pesos." example:"35700"`
	IVA             int64  `json:"iva" doc:"IVA de las líneas afectas incluido en el total, en pesos. Con boleta es 0: el costo queda bruto." example:"5700"`
	CostoTotal      int64  `json:"costo_total" doc:"Costo de la compra, en pesos: con factura, sin el IVA de las líneas afectas; con boleta, bruto. Más el IVA da siempre el total." example:"30000"`
}

// Compra es el detalle de una compra.
type Compra struct {
	CompraResumen
	Lineas   []Linea   `json:"lineas" nullable:"false" doc:"Productos comprados, en el orden en que se enviaron."`
	CreadoEn time.Time `json:"creado_en" doc:"Cuándo se registró."`
}

type Linea struct {
	ProductoID    string `json:"producto_id" doc:"Identificador del producto en el servicio de Productos." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	Cantidad      int64  `json:"cantidad" doc:"Unidades compradas." example:"3"`
	ValorUnitario int64  `json:"valor_unitario" doc:"Precio por unidad antes del descuento, en pesos. Con factura incluye IVA si la línea es afecta." example:"11900"`
	Descuento     int64  `json:"descuento" doc:"Descuento del proveedor, en porcentaje." example:"0"`
	AfectoIVA     bool   `json:"afecto_iva" doc:"Si el producto paga IVA." example:"true"`
	CostoUnitario int64  `json:"costo_unitario" doc:"Costo por unidad con el descuento aplicado, en pesos: sin IVA si es factura y la línea es afecta." example:"10000"`
	Total         int64  `json:"total" doc:"Cantidad por valor unitario, menos el descuento, en pesos." example:"35700"`
}

// RegistrarCompraBody no incluye los montos calculados: los pone el servicio.
type RegistrarCompraBody struct {
	Fecha           string       `json:"fecha" format:"date" doc:"Día de la compra." example:"2027-01-15"`
	ProveedorID     string       `json:"proveedor_id" format:"uuid" minLength:"36" maxLength:"36" doc:"Proveedor ya registrado." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	MedioPago       string       `json:"medio_pago" enum:"transferencia,efectivo,debito,credito" doc:"Cómo se pagó." example:"transferencia"`
	TipoDocumento   string       `json:"tipo_documento" enum:"factura,boleta" doc:"Documento que entregó el proveedor. Define si el costo queda neto o bruto." example:"factura"`
	NumeroDocumento string       `json:"numero_documento,omitempty" maxLength:"50" doc:"Número de la factura o boleta. Es opcional." example:"F-1234"`
	Ubicacion       string       `json:"ubicacion,omitempty" enum:"bodega,tienda,tienda_movil" doc:"Dónde ingresan los productos. Es opcional: si no se envía, la compra queda sin ubicación." example:"bodega"`
	Lineas          []NuevaLinea `json:"lineas" nullable:"false" minItems:"1" maxItems:"200" doc:"Productos comprados."`
}

type NuevaLinea struct {
	ProductoID    string `json:"producto_id" minLength:"1" maxLength:"100" pattern:"^\\S+$" doc:"Identificador del producto en el servicio de Productos. Se guarda tal como llega, sin comprobar que exista." example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	Cantidad      int64  `json:"cantidad" minimum:"1" maximum:"100000" doc:"Unidades compradas." example:"3"`
	ValorUnitario int64  `json:"valor_unitario" minimum:"1" maximum:"100000000" doc:"Precio por unidad antes del descuento, en pesos. Con factura se envía con IVA incluido, si la línea es afecta." example:"11900"`
	Descuento     int64  `json:"descuento,omitempty" minimum:"0" maximum:"100" default:"0" doc:"Descuento del proveedor, en porcentaje entero. Se aplica antes de descontar el IVA." example:"10"`
	AfectoIVA     *bool  `json:"afecto_iva,omitempty" default:"true" doc:"Si el producto paga IVA. Si es falso, no se descuenta IVA aunque sea factura." example:"true"`
}

type RegistrarCompraInput struct {
	Body RegistrarCompraBody
}

type RegistrarCompraOutput struct {
	Location string `header:"Location" doc:"Ruta de la compra registrada."`
	Body     Compra
}

type ListarComprasInput struct {
	Desde       string `query:"desde" format:"date" doc:"Primer día del período, incluido." example:"2027-01-01"`
	Hasta       string `query:"hasta" format:"date" doc:"Último día del período, incluido. No puede ser anterior a desde." example:"2027-01-31"`
	ProveedorID string `query:"proveedor_id" format:"uuid" maxLength:"36" doc:"Solo las compras a este proveedor."`
	ProductoID  string `query:"producto_id" maxLength:"100" doc:"Solo las compras que incluyen este producto."`
}

type ListarComprasBody struct {
	Compras []CompraResumen `json:"compras" nullable:"false" doc:"Compras que cumplen los filtros, de la más reciente a la más antigua."`
	Total   int             `json:"total" doc:"Cantidad de compras que cumplen los filtros." example:"1"`
}

type ListarComprasOutput struct {
	Body ListarComprasBody
}

type CompraRuta struct {
	ID string `path:"id" format:"uuid" minLength:"36" maxLength:"36" doc:"Identificador de la compra."`
}

type CompraOutput struct {
	Body Compra
}

func (m *manejadores) registrarCompras(contrato huma.API) {
	etiquetas := []string{"compras"}
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "listar-compras",
		Method:      http.MethodGet,
		Path:        "/api/compras",
		Summary:     "Lista las compras",
		Description: "Devuelve las compras sin sus líneas, de la más reciente a la más antigua. Los filtros se combinan.",
		Tags:        etiquetas,
	}), m.listarCompras)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{
		OperationID:   "registrar-compra",
		Method:        http.MethodPost,
		Path:          "/api/compras",
		Summary:       "Registra una compra",
		Description:   "Registra una compra con sus productos y calcula su costo. A cada línea se le aplica su descuento. Con factura los valores se envían con IVA y el costo queda neto, salvo en las líneas exentas; con boleta queda bruto. No cambia el costo ni el stock en otros servicios.",
		Tags:          etiquetas,
		DefaultStatus: http.StatusCreated,
	}), m.registrarCompra)
	huma.Register(contrato, conPermiso(permisoConsultar, huma.Operation{
		OperationID: "obtener-compra",
		Method:      http.MethodGet,
		Path:        "/api/compras/{id}",
		Summary:     "Obtiene una compra",
		Description: "Devuelve una compra con sus líneas.",
		Tags:        etiquetas,
	}, http.StatusNotFound), m.obtenerCompra)
}

func (m *manejadores) listarCompras(ctx context.Context, entrada *ListarComprasInput) (*ListarComprasOutput, error) {
	compras, err := m.servicio.ListarCompras(ctx, store.FiltroCompras{
		Desde:       fechaOpcional(entrada.Desde),
		Hasta:       fechaOpcional(entrada.Hasta),
		ProveedorID: normalizarID(entrada.ProveedorID),
		ProductoID:  entrada.ProductoID,
	})
	var deCampo *service.ErrorCampo
	if errors.As(err, &deCampo) {
		// Los datos de esta operación vienen en la URL, no en el cuerpo.
		return nil, errorDeCampo("query."+deCampo.Campo, deCampo.Mensaje)
	}
	if err != nil {
		return nil, errorDeDominio(err)
	}
	lista := convertir(compras, resumenDesdeDominio)
	return &ListarComprasOutput{Body: ListarComprasBody{Compras: lista, Total: len(lista)}}, nil
}

func (m *manejadores) registrarCompra(ctx context.Context, entrada *RegistrarCompraInput) (*RegistrarCompraOutput, error) {
	compra, err := m.servicio.RegistrarCompra(ctx, service.NuevaCompra{
		Fecha:           fecha(entrada.Body.Fecha),
		ProveedorID:     normalizarID(entrada.Body.ProveedorID),
		MedioPago:       entrada.Body.MedioPago,
		TipoDocumento:   entrada.Body.TipoDocumento,
		NumeroDocumento: entrada.Body.NumeroDocumento,
		Ubicacion:       entrada.Body.Ubicacion,
		Lineas:          convertir(entrada.Body.Lineas, lineaADominio),
	})
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &RegistrarCompraOutput{Location: "/api/compras/" + compra.ID, Body: compraDesdeDominio(compra)}, nil
}

func (m *manejadores) obtenerCompra(ctx context.Context, entrada *CompraRuta) (*CompraOutput, error) {
	compra, err := m.servicio.ObtenerCompra(ctx, normalizarID(entrada.ID))
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return &CompraOutput{Body: compraDesdeDominio(compra)}, nil
}

// lineaADominio pasa la línea al service. AfectoIVA es un puntero para distinguir
// false de no enviado; Huma ya puso el valor por defecto, así que nunca es nil.
func lineaADominio(l NuevaLinea) service.NuevaLinea {
	return service.NuevaLinea{
		ProductoID:    l.ProductoID,
		Cantidad:      l.Cantidad,
		ValorUnitario: l.ValorUnitario,
		Descuento:     l.Descuento,
		AfectoIVA:     *l.AfectoIVA,
	}
}

func resumenDesdeDominio(c store.Compra) CompraResumen {
	return CompraResumen{
		ID:              c.ID,
		Numero:          c.Numero,
		Fecha:           c.Fecha.Format(time.DateOnly),
		ProveedorID:     c.ProveedorID,
		ProveedorNombre: c.ProveedorNombre,
		MedioPago:       c.MedioPago,
		TipoDocumento:   c.TipoDocumento,
		NumeroDocumento: c.NumeroDocumento,
		Ubicacion:       c.Ubicacion,
		Unidades:        c.Unidades,
		Total:           c.Total,
		IVA:             c.IVA,
		CostoTotal:      c.CostoTotal,
	}
}

func compraDesdeDominio(c store.Compra) Compra {
	return Compra{
		CompraResumen: resumenDesdeDominio(c),
		Lineas:        convertir(c.Lineas, func(l store.Linea) Linea { return Linea(l) }),
		CreadoEn:      c.CreadoEn,
	}
}
