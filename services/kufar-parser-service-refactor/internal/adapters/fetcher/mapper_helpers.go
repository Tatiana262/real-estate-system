package fetcher

import (
	"strconv"
	"strings"
	"unicode"
)

func NormalizeStringPtr(s *string) *string {
	if s == nil {
		return nil
	}
	normalized := NormalizeFilterValue(*s)
	return &normalized
}


func NormalizeFilterValue(s string) string {

	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	s = strings.ToLower(s)

	r := []rune(s)

	r[0] = unicode.ToUpper(r[0])

	return string(r)
}


func NormalizeStringSlice(slice []string) []string {
	if slice == nil {
		return nil
	}
	normalized := make([]string, len(slice))
	for i, s := range slice {
		normalized[i] = NormalizeFilterValue(s)
	}
	return normalized
}

func NormalizeRegion(rawRegion string) string {
	region := strings.TrimSpace(rawRegion)

	region = strings.TrimSuffix(region, ".")

	if strings.HasSuffix(region, "обл") {
		baseName := strings.TrimSpace(strings.TrimSuffix(region, "обл"))
		return baseName + " область"
	}

	return region
}


func paramsToMap(params []apiParameter) map[string]apiParameter {
	m := make(map[string]apiParameter)
	for _, p := range params {
		m[p.ParamName] = p
	}
	return m
}


func parsePrice(s string) (float64, error) {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	return float64(i) / 100.0, nil
}


func getStringPtr(value interface{}) *string {
	if val, ok := value.(string); ok {
		return &val
	}
	return nil
}


func getInt16Ptr(value interface{}) *int16 {
	if val, ok := value.(float64); ok {
		v := int16(val)
		return &v
	}
	
	if val, ok := value.(string); ok {
		if i, err := strconv.ParseInt(val, 10, 16); err == nil {
			v := int16(i)
			return &v
		}
	}
	
	if arVal, ok := value.([]interface{}); ok && len(arVal) == 1 {
		if val, ok1 := arVal[0].(float64); ok1 {
			v := int16(val)
			return &v
		}
	}

	return nil
}


func getInt8Ptr(value interface{}) *int8 {
	if val, ok := value.(float64); ok {
		v := int8(val)
		return &v
	}
	if val, ok := value.(string); ok {
		if i, err := strconv.ParseInt(val, 10, 8); err == nil {
			v := int8(i)
			return &v
		}
	}
	if arVal, ok := value.([]interface{}); ok && len(arVal) == 1 {
		if val, ok1 := arVal[0].(float64); ok1 {
			v := int8(val)
			return &v
		}
	}

	return nil
}

func getFloat64Ptr(value interface{}) *float64 {
	if val, ok := value.(float64); ok {
		return &val
	}
	return nil
}

func getBoolPtr(value interface{}) *bool {
	if val, ok := value.(bool); ok {
		return &val
	}
	return nil
}

func getStringSlice(value interface{}) []string {
	if slice, ok := value.([]interface{}); ok {
		result := make([]string, 0, len(slice))
		for _, item := range slice {
			if str, ok := item.(string); ok {
				result = append(result, str)
			}
		}
		return result
	}

	return nil
}

func getInt16Slice(value interface{}) []int16 {
	if slice, ok := value.([]interface{}); ok {
		result := make([]int16, 0, len(slice))
		for _, item := range slice {
			if num, ok := item.(float64); ok {
				result = append(result, int16(num))
			} else if str, ok := item.(string); ok {
				if i, err := strconv.ParseInt(str, 10, 16); err == nil {
					result = append(result, int16(i))
				}
			}
		}
		return result
	}
	
	return nil
}
