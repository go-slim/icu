package icu

import "go-slim.dev/icu/ast"

// SimpleFormatter 是简单格式化接口
// 用于处理没有类型和选项的简单占位符，如 {name}
//
// 示例:
//
//	type MySimpleFormatter struct{}
//
//	func (f *MySimpleFormatter) Format(value interface{}) (string, error) {
//	    return fmt.Sprint(value), nil
//	}
type SimpleFormatter interface {
	Format(value any) (string, error)
}

// SpecialFormatter 是特殊格式化接口
// 用于处理带有类型和选项的复杂占位符，如 {count, number, style: "currency", currency: "CNY"}
//
// 示例:
//
//	type CurrencyFormatter struct{}
//
//	func (f *CurrencyFormatter) Format(ctx *FormatContext, p *Placeholder) (string, error) {
//	    // 获取变量值
//	    value, _ := ctx.GetVariable(p.Name)
//
//	    // 获取货币代码，默认为 CNY
//	    currency := "CNY"
//	    if c, ok := p.Options["currency"].(string); ok && c != "" {
//	        currency = c
//	    }
//	    // 实现货币格式化逻辑
//	    return fmt.Sprintf("%s %.2f", currency, value), nil
//	}
type SpecialFormatter interface {
	Format(ctx *Context, p *ast.Placeholder) (string, error)
}

// DefaultFormatters 返回默认的格式化器映射
func DefaultFormatters() map[string]SpecialFormatter {
	return map[string]SpecialFormatter{
		"number":   &NumberFormatter{},
		"date":     &DateFormatter{},
		"time":     &TimeFormatter{},
		"plural":   &PluralFormatter{},
		"select":   &SelectFormatter{},
		"ordinal":  &OrdinalFormatter{},
		"duration": &DurationFormatter{},
	}
}
