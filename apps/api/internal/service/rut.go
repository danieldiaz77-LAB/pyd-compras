package service

import (
	"regexp"
	"strconv"
	"strings"
)

// formatoRUT acepta 7 u 8 dígitos, todos los puntos o ninguno, y el guion con el
// dígito verificador.
var formatoRUT = regexp.MustCompile(`^[1-9]\d?(\.\d{3}){2}-[\dkK]$|^[1-9]\d{6,7}-[\dkK]$`)

// normalizarRUT deja el RUT sin puntos y con K mayúscula, para que el mismo RUT
// escrito de dos formas sea igual. Devuelve false si no es válido.
func normalizarRUT(texto string) (string, bool) {
	if !formatoRUT.MatchString(texto) {
		return "", false
	}
	rut := strings.ToUpper(strings.ReplaceAll(texto, ".", ""))
	numero, verificador, _ := strings.Cut(rut, "-")
	return rut, verificador == digitoVerificador(numero)
}

// digitoVerificador calcula el módulo 11: multiplica los dígitos, de derecha a
// izquierda, por 2, 3, 4, 5, 6 y 7, y vuelve a empezar.
func digitoVerificador(numero string) string {
	suma := 0
	for i := range len(numero) {
		digito := int(numero[len(numero)-1-i] - '0')
		suma += digito * (2 + i%6)
	}
	switch resto := 11 - suma%11; resto {
	case 11:
		return "0"
	case 10:
		return "K"
	default:
		return strconv.Itoa(resto)
	}
}
