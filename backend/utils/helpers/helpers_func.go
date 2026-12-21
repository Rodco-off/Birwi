package helpers

import (
	"strconv"
	"strings"
)

func IsNumeric(value string) bool {
	_, err := strconv.ParseFloat(value, 64)
	return err == nil
}

func RemoveTypeCompanyFromName(name string) string {
	types := map[string]struct{}{
		"ООО": {}, "ЗАО": {}, "ОАО": {}, "ПАО": {}, "ИП": {},
		"АО": {}, "НКО": {}, "ФГУП": {}, "ГК": {}, "СП": {}, "ТОО": {},
		"АК": {}, "АНК": {}, "НК": {},
	}
	words := strings.Fields(strings.ToUpper(name))
	var result []string
	for _, w := range words {
		w = strings.Trim(w, `"«»,.()`)
		if _, isType := types[w]; isType {
			continue
		}
		result = append(result, w)
	}
	return strings.Join(result, " ")
}
