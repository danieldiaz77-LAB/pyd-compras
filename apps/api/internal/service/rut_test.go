package service

import "testing"

func TestNormalizarRUT(t *testing.T) {
	for _, caso := range []struct {
		nombre, texto, esperado string
	}{
		{"sin puntos", "11111111-1", "11111111-1"},
		{"con puntos", "11.111.111-1", "11111111-1"},
		{"siete dígitos", "1.000.005-K", "1000005-K"},
		{"k minúscula", "1000005-k", "1000005-K"},
		{"verificador 0", "1000013-0", "1000013-0"},
		{"verificador incorrecto", "11111111-2", ""},
		{"K donde va un número", "11111111-K", ""},
		{"sin guion", "111111111", ""},
		{"puntos a medias", "11.111111-1", ""},
		{"puntos en otro lugar", "1.111.1111-1", ""},
		{"muy corto", "111111-1", ""},
		{"muy largo", "111111111-1", ""},
		{"empieza con cero", "01111111-1", ""},
		{"con letras", "1111111A-1", ""},
		{"con espacio en medio", "11111111 -1", ""},
		{"vacío", "", ""},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			rut, valido := normalizarRUT(caso.texto)
			if valido != (caso.esperado != "") || valido && rut != caso.esperado {
				t.Fatalf("normalizarRUT(%q) = %q, %t; se esperaba %q", caso.texto, rut, valido, caso.esperado)
			}
		})
	}
}
