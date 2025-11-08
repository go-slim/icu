package util

import (
	"fmt"
	"time"
)

// ParseTime 从上下文中解析时间
func ParseTime(getVariable func(string) (any, bool), name string) (time.Time, error) {
	value, exists := getVariable(name)
	if !exists {
		return time.Time{}, fmt.Errorf("variable %s not found", name)
	}

	switch v := value.(type) {
	case time.Time:
		return v, nil
	case *time.Time:
		if v == nil {
			return time.Time{}, fmt.Errorf("time is nil")
		}
		return *v, nil
	case int64, int32, int:
		return time.Unix(ToInt64(v), 0), nil
	case float64:
		return time.Unix(int64(v), 0), nil
	case string:
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t, nil
		}
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t, nil
		}
		return time.Time{}, fmt.Errorf("invalid time format: %s", v)
	default:
		return time.Time{}, fmt.Errorf("unsupported time type: %T", value)
	}
}

// ToDuration 将各种类型转换为 time.Duration
func ToDuration(value any) (time.Duration, bool) {
	switch v := value.(type) {
	case time.Duration:
		return v, true
	case *time.Duration:
		if v == nil {
			return 0, false
		}
		return *v, true
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return time.Duration(v.(int64)), true
	case float32, float64:
		return time.Duration(v.(float64)), true
	case string:
		d, err := time.ParseDuration(v)
		if err == nil {
			return d, true
		}
	}
	return 0, false
}
