package helpers

import "strconv"

func IsValidUint(value string) bool {
	_, err := strconv.ParseUint(value, 10, 64)
	return err == nil
}
