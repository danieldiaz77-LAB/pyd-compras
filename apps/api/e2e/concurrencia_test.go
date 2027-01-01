//go:build e2e

package e2e

import (
	"net/http"
	"strconv"
	"sync"
	"testing"
)

// simultaneas ejecuta la función n veces a la vez y cuenta los códigos.
func simultaneas(n int, pedir func(numero int) respuestaAPI) map[int]int {
	respuestas := make([]respuestaAPI, n)
	largada := make(chan struct{})
	var grupo sync.WaitGroup
	for numero := range n {
		grupo.Go(func() {
			<-largada
			respuestas[numero] = pedir(numero)
		})
	}
	close(largada)
	grupo.Wait()
	estados := map[int]int{}
	for _, r := range respuestas {
		estados[r.Estado]++
	}
	return estados
}

func TestPeticionesSimultaneasReal(t *testing.T) {
	cliente := levantarAPI(t, "test")(consultarCompras, operarCompras, administrarCompras)
	i := nuevoInforme("Peticiones simultáneas")
	i.seccion("Resultado")

	estados := simultaneas(20, func(int) respuestaAPI {
		return cliente.pedir(http.MethodPost, "/api/proveedores", proveedor("Proveedor", "fijo"), nil)
	})
	var proveedores listaProveedores
	cliente.exigir(200, http.MethodGet, "/api/proveedores", nil, &proveedores)
	ids := map[string]bool{}
	for _, p := range proveedores.Proveedores {
		ids[p.ID] = true
	}
	i.linea("20 proveedores a la vez: %d creados, %d ids distintos", estados[201], len(ids))
	proveedorID := proveedores.Proveedores[0].ID

	// Cada compra lleva una cantidad distinta para comprobar que no se mezclan.
	estados = simultaneas(20, func(numero int) respuestaAPI {
		return cliente.pedir(http.MethodPost, "/api/compras", compra(proveedorID, "2027-01-15", "boleta", lineaCompra(productoA, numero+1, 100)), nil)
	})
	var compras listaCompras
	cliente.exigir(200, http.MethodGet, "/api/compras", nil, &compras)
	numeros, cantidades := map[int64]bool{}, map[int64]bool{}
	for _, c := range compras.Compras {
		if c.Numero < 1 || c.Numero > 20 || c.Total != c.Unidades*100 {
			t.Errorf("compra inesperada: %s", c)
		}
		numeros[c.Numero], cantidades[c.Unidades] = true, true
	}
	i.linea("20 compras a la vez: %d creadas, %d guardadas, %d números distintos del 1 al 20, %d cantidades distintas", estados[201], compras.Total, len(numeros), len(cantidades))

	// Uno cambia el nombre y otro el tipo: deben quedar los dos cambios.
	ruta := "/api/proveedores/" + proveedorID
	aceptados, completos := 0, 0
	for range 20 {
		cliente.exigir(200, http.MethodPatch, ruta, proveedor("Antes", "fijo"), nil)
		cambios := []map[string]any{{"nombre": "Después"}, {"tipo": "ocasional"}}
		estados = simultaneas(2, func(numero int) respuestaAPI {
			return cliente.pedir(http.MethodPatch, ruta, cambios[numero], nil)
		})
		aceptados += estados[200]
		var p datosProveedor
		cliente.exigir(200, http.MethodGet, ruta, nil, &p)
		if p.Nombre == "Después" && p.Tipo == "ocasional" {
			completos++
		}
	}
	i.linea("20 veces, dos ediciones de campos distintos: %d aceptadas, %d veces quedaron las dos", aceptados, completos)

	// El mismo RUT escrito de dos formas: solo una alta lo puede tomar.
	escrituras := []string{"11.111.111-1", "11111111-1"}
	estados = simultaneas(20, func(numero int) respuestaAPI {
		return cliente.pedir(http.MethodPost, "/api/proveedores", con(proveedor("Con RUT", "fijo"), "rut", escrituras[numero%2]), nil)
	})
	i.linea("20 proveedores a la vez con el mismo RUT: %d creado, %d rechazados con 409", estados[201], estados[409])

	// Cada corrección pone un valor distinto, así que cada una debe quedar registrada.
	rutaCompra := "/api/compras/" + compras.Compras[0].ID
	estados = simultaneas(20, func(numero int) respuestaAPI {
		return cliente.pedir(http.MethodPatch, rutaCompra, map[string]any{"numero_documento": strconv.Itoa(numero + 1)}, nil)
	})
	var corregida datosCompra
	cliente.exigir(200, http.MethodGet, rutaCompra, nil, &corregida)
	encadenados := 0
	for n, cambio := range corregida.Cambios {
		if n == 0 || *cambio.Campos[0].Antes == *corregida.Cambios[n-1].Campos[0].Despues {
			encadenados++
		}
	}
	i.linea("20 correcciones a la vez de una compra: %d aceptadas, %d registradas, %d parten del valor que dejó la anterior", estados[200], len(corregida.Cambios), encadenados)

	estados = simultaneas(20, func(int) respuestaAPI {
		return cliente.pedir(http.MethodPost, rutaCompra+"/anulacion", nil, nil)
	})
	i.linea("20 anulaciones a la vez de una compra: %d aceptada, %d rechazadas con 409", estados[200], estados[409])
	i.comparar(t, "concurrencia.golden.md")
}
