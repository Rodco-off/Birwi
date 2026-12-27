package helpers

import (
	"fmt"
	"strconv"
	"strings"
	"time"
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

func StringPtrORNil(str string) *string {
	if str == "" {
		return nil
	}

	return &str
}

func GetRegistrationDateFromString(dateStr string) (*time.Time, error) {
	if dateStr == "" {
		return nil, fmt.Errorf("empty date string")
	}

	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse date string: %w", err)
	}

	return &t, nil
}
