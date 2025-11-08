package util

import (
	"fmt"
	"strconv"
)

// NumberValue 表示一个数字值，保留原始类型信息
type NumberValue struct {
	IntVal   int64
	UintVal  uint64
	FloatVal float64
	IsFloat  bool
	IsSigned bool
}

func (n *NumberValue) Float64() float64 {
	if n.IsFloat {
		return n.FloatVal
	}
	if n.IsSigned {
		return float64(n.IntVal)
	}
	return float64(n.UintVal)
}

func (n *NumberValue) IsInteger() bool {
	return !n.IsFloat
}

// ParseNumber 将任意数字类型解析为 NumberValue
func ParseNumber(value interface{}) (*NumberValue, error) {
	switch v := value.(type) {
	case int:
		return &NumberValue{IntVal: int64(v), IsSigned: true}, nil
	case int8:
		return &NumberValue{IntVal: int64(v), IsSigned: true}, nil
	case int16:
		return &NumberValue{IntVal: int64(v), IsSigned: true}, nil
	case int32:
		return &NumberValue{IntVal: int64(v), IsSigned: true}, nil
	case int64:
		return &NumberValue{IntVal: v, IsSigned: true}, nil
	case uint:
		return &NumberValue{UintVal: uint64(v)}, nil
	case uint8:
		return &NumberValue{UintVal: uint64(v)}, nil
	case uint16:
		return &NumberValue{UintVal: uint64(v)}, nil
	case uint32:
		return &NumberValue{UintVal: uint64(v)}, nil
	case uint64:
		return &NumberValue{UintVal: v}, nil
	case float32:
		return &NumberValue{FloatVal: float64(v), IsFloat: true}, nil
	case float64:
		return &NumberValue{FloatVal: v, IsFloat: true}, nil
	case string:
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return &NumberValue{IntVal: i, IsSigned: true}, nil
		}
		if u, err := strconv.ParseUint(v, 10, 64); err == nil {
			return &NumberValue{UintVal: u}, nil
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return &NumberValue{FloatVal: f, IsFloat: true}, nil
		}
		return nil, fmt.Errorf("cannot parse string as number: %s", v)
	default:
		return nil, fmt.Errorf("unsupported number type: %T", value)
	}
}

// ToInt64 将各种整数类型转换为 int64
func ToInt64(value interface{}) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int8:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint:
		return int64(v)
	case uint8:
		return int64(v)
	case uint16:
		return int64(v)
	case uint32:
		return int64(v)
	case uint64:
		return int64(v)
	default:
		return 0
	}
}

// ToFloat64 将各种数值类型转换为 float64
func ToFloat64(value interface{}) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int8:
		return float64(v), nil
	case int16:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint:
		return float64(v), nil
	case uint8:
		return float64(v), nil
	case uint16:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("cannot convert %q to float64: %w", v, err)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", value)
	}
}
