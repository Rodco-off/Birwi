package helpers

import (
	"strconv"
)

func IsNumeric(value string) bool {
	_, err := strconv.ParseFloat(value, 64)
	return err == nil
}
