package referencia

import "strings"

func SubstituirSubstring(texto, antigo, novo string) string {
	return strings.ReplaceAll(texto, antigo, novo)
}
