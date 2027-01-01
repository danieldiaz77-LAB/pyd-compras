package service

import (
	"context"
	"errors"
	"testing"

	"github.com/danieldiaz77-LAB/pyd-compras/apps/api/internal/store"
)

func puntero[T any](valor T) *T { return &valor }

// exigirCampo comprueba el campo del error, o que no haya error si viene vacío.
func exigirCampo(t *testing.T, err error, campo string) {
	t.Helper()
	var deCampo *ErrorCampo
	errors.As(err, &deCampo)
	if campo == "" && err != nil || campo != "" && (deCampo == nil || deCampo.Campo != campo) {
		t.Fatalf("campo esperado %q, error %v", campo, err)
	}
}

func crearProveedor(t *testing.T, servicio *Compras, nombre string) store.Proveedor {
	t.Helper()
	proveedor, err := servicio.CrearProveedor(context.Background(), NuevoProveedor{Nombre: nombre, Tipo: "fijo"})
	if err != nil {
		t.Fatal(err)
	}
	return proveedor
}

func TestCrearProveedor(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	primero := crearProveedor(t, servicio, "  Distribuidora  ")
	if primero.Nombre != "Distribuidora" {
		t.Errorf("no se quitaron los espacios: %q", primero.Nombre)
	}
	if repetido := crearProveedor(t, servicio, "Distribuidora"); repetido.ID == primero.ID {
		t.Error("dos proveedores quedaron con el mismo id")
	}
	_, err := servicio.CrearProveedor(context.Background(), NuevoProveedor{Nombre: " \t", Tipo: "fijo"})
	exigirCampo(t, err, "nombre")
	if lista, _ := servicio.ListarProveedores(context.Background()); len(lista) != 2 {
		t.Fatalf("se esperaban 2 proveedores, hay %d", len(lista))
	}
}

func TestActualizarProveedor(t *testing.T) {
	for _, caso := range []struct {
		nombre               string
		cambios              CambiosProveedor
		campo                string
		nombreFinal, tipoFin string
	}{
		{"sin cambios", CambiosProveedor{}, "", "Editorial", "fijo"},
		{"solo el nombre", CambiosProveedor{Nombre: puntero(" Otra ")}, "", "Otra", "fijo"},
		{"solo el tipo", CambiosProveedor{Tipo: puntero("ocasional")}, "", "Editorial", "ocasional"},
		{"tipo bueno y nombre en blanco", CambiosProveedor{Nombre: puntero(" "), Tipo: puntero("ocasional")}, "nombre", "Editorial", "fijo"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio := Nuevo(store.NuevaMemoria())
			antes := crearProveedor(t, servicio, "Editorial")
			_, err := servicio.ActualizarProveedor(context.Background(), antes.ID, caso.cambios)
			exigirCampo(t, err, caso.campo)
			despues, err := servicio.ObtenerProveedor(context.Background(), antes.ID)
			if err != nil {
				t.Fatal(err)
			}
			if despues.Nombre != caso.nombreFinal || despues.Tipo != caso.tipoFin || !despues.CreadoEn.Equal(antes.CreadoEn) {
				t.Fatalf("quedó %+v", despues)
			}
		})
	}
}

func TestProveedorQueNoExiste(t *testing.T) {
	servicio := Nuevo(store.NuevaMemoria())
	if _, err := servicio.ObtenerProveedor(context.Background(), "x"); !errors.Is(err, store.ErrProveedorNoExiste) {
		t.Errorf("al leer llegó %v", err)
	}
	if _, err := servicio.ActualizarProveedor(context.Background(), "x", CambiosProveedor{}); !errors.Is(err, store.ErrProveedorNoExiste) {
		t.Errorf("al editar llegó %v", err)
	}
}

func TestRUTDelProveedor(t *testing.T) {
	ctx := context.Background()
	servicio := Nuevo(store.NuevaMemoria())
	conRUT := func(rut string) (store.Proveedor, error) {
		return servicio.CrearProveedor(ctx, NuevoProveedor{Nombre: "Editorial", Tipo: "fijo", RUT: rut, Direccion: " Calle Ficticia 123 "})
	}
	primero, err := conRUT(" 11.111.111-1 ")
	if err != nil || primero.RUT != "11111111-1" || primero.Direccion != "Calle Ficticia 123" {
		t.Fatalf("quedó %+v, error %v", primero, err)
	}
	_, err = conRUT("11111111-2")
	exigirCampo(t, err, "rut")
	if _, err = conRUT("11111111-1"); !errors.Is(err, store.ErrRUTRepetido) {
		t.Errorf("RUT repetido al crear: llegó %v", err)
	}
	// Varios proveedores pueden no tener RUT.
	segundo := crearProveedor(t, servicio, "Sin RUT")
	crearProveedor(t, servicio, "Tampoco tiene")

	editar := func(id, rut string) error {
		_, err := servicio.ActualizarProveedor(ctx, id, CambiosProveedor{RUT: &rut})
		return err
	}
	if err := editar(segundo.ID, "11.111.111-1"); !errors.Is(err, store.ErrRUTRepetido) {
		t.Errorf("RUT repetido al editar: llegó %v", err)
	}
	exigirCampo(t, editar(segundo.ID, "123"), "rut")
	if quedo, _ := servicio.ObtenerProveedor(ctx, segundo.ID); quedo.RUT != "" {
		t.Errorf("un cambio rechazado dejó el RUT %q", quedo.RUT)
	}
	if err := editar(primero.ID, "11.111.111-1"); err != nil {
		t.Errorf("repetir el RUT propio no es un conflicto: %v", err)
	}
	// Al borrarlo, otro proveedor lo puede usar.
	if err := editar(primero.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := editar(segundo.ID, "11111111-1"); err != nil {
		t.Errorf("el RUT borrado sigue ocupado: %v", err)
	}
	if _, err := servicio.ActualizarProveedor(ctx, primero.ID, CambiosProveedor{Direccion: puntero("")}); err != nil {
		t.Fatal(err)
	}
	if quedo, _ := servicio.ObtenerProveedor(ctx, primero.ID); quedo.RUT != "" || quedo.Direccion != "" {
		t.Errorf("no se borraron los datos: %+v", quedo)
	}
}
