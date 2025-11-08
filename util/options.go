package util

import (
	"fmt"
	"strconv"
)

// GetBoolOption 从map中获取布尔选项
func GetBoolOption(options map[string]interface{}, key string, defaultValue bool) bool {
	if options == nil {
		return defaultValue
	}

	v, ok := options[key]
	if !ok {
		return defaultValue
	}

	switch b := v.(type) {
	case bool:
		return b
	case string:
		return b == "true" || b == "1" || b == "yes"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		switch n := v.(type) {
		case int:
			return n != 0
		case int8:
			return n != 0
		case int16:
			return n != 0
		case int32:
			return n != 0
		case int64:
			return n != 0
		case uint:
			return n != 0
		case uint8:
			return n != 0
		case uint16:
			return n != 0
		case uint32:
			return n != 0
		case uint64:
			return n != 0
		}
	case float32, float64:
		switch n := v.(type) {
		case float32:
			return n != 0
		case float64:
			return n != 0
		}
	}

	return defaultValue
}

// GetStringOption 从map中获取字符串选项
func GetStringOption(options map[string]interface{}, key, defaultValue string) string {
	if options == nil {
		return defaultValue
	}

	v, ok := options[key]
	if !ok {
		return defaultValue
	}

	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	case fmt.Stringer:
		return s.String()
	case error:
		return s.Error()
	default:
		return fmt.Sprint(v)
	}
}

// GetIntOption 从map中获取整数选项
func GetIntOption(options map[string]interface{}, key string, defaultValue int) int {
	if options == nil {
		return defaultValue
	}

	v, ok := options[key]
	if !ok {
		return defaultValue
	}

	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float32:
		return int(n)
	case float64:
		return int(n)
	case string:
		if i, err := strconv.Atoi(n); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return int(f)
		}
	}

	return defaultValue
}
