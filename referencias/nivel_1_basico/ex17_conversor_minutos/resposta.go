package referencia

import "fmt"

func ConverterMinutos(minutos int) string {
	if minutos < 0 {
		minutos = 0
	}
	return fmt.Sprintf("%dh %dm", minutos/60, minutos%60)
}
