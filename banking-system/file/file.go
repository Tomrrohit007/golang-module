package file

import (
	"fmt"
	"os"
	"strconv"
)

func ReadValue(filePath string) float64 {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return 0
	}

	valueText := string(data)
	value, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return 0
	}
	return value
}

func WriteValue(value float64, filePath string) {
	stringValue := fmt.Sprint(value)
	os.WriteFile(filePath, []byte(stringValue), 0644)
}
