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
}

var _ Store = (*Memoria)(nil)

// NuevaMemoria crea un almacén vacío.
func NuevaMemoria() *Memoria {
	return &Memoria{proveedores: map[string]Proveedor{}}
}

func (m *Memoria) CrearProveedor(_ context.Context, proveedor Proveedor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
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
	m.proveedores[id] = nuevo
	return nuevo, nil
}
