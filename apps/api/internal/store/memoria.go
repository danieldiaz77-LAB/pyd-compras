package store

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Memoria guarda los datos en el proceso: se pierden al reiniciar la API. Un
// solo candado protege todo, así que cada escritura se ve completa o no se ve.
type Memoria struct {
	mu          sync.RWMutex
	proveedores map[string]Proveedor
	compras     map[string]Compra
}

var _ Store = (*Memoria)(nil)

// NuevaMemoria crea un almacén vacío.
func NuevaMemoria() *Memoria {
	return &Memoria{proveedores: map[string]Proveedor{}, compras: map[string]Compra{}}
}

func (m *Memoria) CrearProveedor(_ context.Context, proveedor Proveedor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rutRepetido(proveedor) {
		return ErrRUTRepetido
	}
	m.proveedores[proveedor.ID] = proveedor
	return nil
}

// ListarProveedores no distingue mayúsculas al ordenar. El id desempata para que
// el orden no cambie entre consultas cuando el nombre se repite.
func (m *Memoria) ListarProveedores(_ context.Context) ([]Proveedor, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.SortedFunc(maps.Values(m.proveedores), func(a, b Proveedor) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Nombre), strings.ToLower(b.Nombre)), cmp.Compare(a.ID, b.ID))
	}), nil
}

func (m *Memoria) ObtenerProveedor(_ context.Context, id string) (Proveedor, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	proveedor, existe := m.proveedores[id]
	if !existe {
		return Proveedor{}, ErrProveedorNoExiste
	}
	return proveedor, nil
}

func (m *Memoria) ActualizarProveedor(_ context.Context, id string, cambiar func(Proveedor) (Proveedor, error)) (Proveedor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	proveedor, existe := m.proveedores[id]
	if !existe {
		return Proveedor{}, ErrProveedorNoExiste
	}
	nuevo, err := cambiar(proveedor)
	if err != nil {
		return Proveedor{}, err
	}
	if m.rutRepetido(nuevo) {
		return Proveedor{}, ErrRUTRepetido
	}
	m.proveedores[id] = nuevo
	return nuevo, nil
}

// rutRepetido dice si otro proveedor tiene el mismo RUT. Varios pueden no tener.
// Se llama con el candado tomado.
func (m *Memoria) rutRepetido(proveedor Proveedor) bool {
	if proveedor.RUT == "" {
		return false
	}
	for _, otro := range m.proveedores {
		if otro.ID != proveedor.ID && otro.RUT == proveedor.RUT {
			return true
		}
	}
	return false
}

// RegistrarCompra numera desde 1. Las compras no se borran, así que la cantidad
// guardada da el número siguiente.
func (m *Memoria) RegistrarCompra(_ context.Context, compra Compra) (Compra, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, existe := m.proveedores[compra.ProveedorID]; !existe {
		return Compra{}, ErrProveedorNoExiste
	}
	compra.Numero = int64(len(m.compras)) + 1
	m.compras[compra.ID] = compra
	return m.conProveedor(compra), nil
}

func (m *Memoria) ActualizarCompra(_ context.Context, id string, cambiar func(Compra) (Compra, error)) (Compra, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	compra, existe := m.compras[id]
	if !existe {
		return Compra{}, ErrCompraNoExiste
	}
	nueva, err := cambiar(compra)
	if err != nil {
		return Compra{}, err
	}
	if _, existe := m.proveedores[nueva.ProveedorID]; !existe {
		return Compra{}, ErrProveedorNoExiste
	}
	m.compras[id] = nueva
	return m.conProveedor(nueva), nil
}

// ListarCompras desempata por número las compras del mismo día.
func (m *Memoria) ListarCompras(_ context.Context, filtro FiltroCompras) ([]Compra, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var compras []Compra
	for _, compra := range m.compras {
		if filtro.incluye(compra) {
			compras = append(compras, m.conProveedor(compra))
		}
	}
	slices.SortFunc(compras, func(a, b Compra) int {
		return cmp.Or(b.Fecha.Compare(a.Fecha), cmp.Compare(b.Numero, a.Numero))
	})
	return compras, nil
}

func (m *Memoria) ObtenerCompra(_ context.Context, id string) (Compra, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	compra, existe := m.compras[id]
	if !existe {
		return Compra{}, ErrCompraNoExiste
	}
	return m.conProveedor(compra), nil
}

// conProveedor agrega el nombre actual del proveedor. Se llama con el candado
// tomado.
func (m *Memoria) conProveedor(compra Compra) Compra {
	compra.ProveedorNombre = m.proveedores[compra.ProveedorID].Nombre
	return compra
}

func (f FiltroCompras) incluye(compra Compra) bool {
	return (f.Desde == nil || !compra.Fecha.Before(*f.Desde)) &&
		(f.Hasta == nil || !compra.Fecha.After(*f.Hasta)) &&
		(f.ProveedorID == "" || compra.ProveedorID == f.ProveedorID) &&
		(f.ProductoID == "" || slices.ContainsFunc(compra.Lineas, func(l Linea) bool { return l.ProductoID == f.ProductoID }))
}
