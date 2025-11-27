package helper

import (
	"log"
	"strconv"
	"strings"
)

func ParseStringToFloat(value string) float64 {

	numberStr := strings.Replace(value, ".", "", -1)    // Remove os pontos (separador de milhar)
	numberStr = strings.Replace(numberStr, ",", ".", 1) // Substitui a vírgula por ponto (separador decimal)

	number, errParse := strconv.ParseFloat(numberStr, 64)
	if errParse != nil {
		log.Fatalf("Erro ao converter string para float: %v", errParse)
	}

	return number
}
