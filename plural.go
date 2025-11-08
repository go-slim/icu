package icu

import (
	"fmt"
	"strconv"
	"strings"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/util"
)

// PluralFormatter 复数格式化器
type PluralFormatter struct{}

// Format 实现复数格式化
func (f *PluralFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	value, _ := ctx.GetVariable(p.Name)
	n, err := util.ToFloat64(value)
	if err != nil {
		return "", fmt.Errorf("plural formatter: %w", err)
	}

	for _, c := range p.Cases {
		if matchPluralRule(c.Selector, n) {
			return renderCaseValue(c.Value, n, ctx)
		}
	}

	return "", nil
}

// SelectFormatter 选择器格式化器
type SelectFormatter struct{}

// Format 实现选择器格式化
func (f *SelectFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	value, _ := ctx.GetVariable(p.Name)
	selector := fmt.Sprint(value)

	for _, c := range p.Cases {
		if c.Selector == selector || c.Selector == "other" {
			return renderCaseValue(c.Value, value, ctx)
		}
	}

	return "", nil
}

// matchPluralRule 检查数值是否匹配指定的复数规则
func matchPluralRule(rule string, n float64) bool {
	if strings.HasPrefix(rule, "=") {
		expected, err := strconv.ParseFloat(rule[1:], 64)
		if err != nil {
			return false
		}
		return n == expected
	}

	if strings.Contains(rule, "-") {
		parts := strings.Split(rule, "-")
		if len(parts) != 2 {
			return false
		}

		var min, max float64
		var err error

		if parts[0] != "" {
			min, err = strconv.ParseFloat(parts[0], 64)
			if err != nil {
				return false
			}
		} else {
			min = -1 << 63
		}

		if parts[1] != "" {
			max, err = strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return false
			}
		} else {
			max = 1<<63 - 1
		}

		return n >= min && n <= max
	}

	switch rule {
	case "one":
		return n == 1 || n == 0
	case "two":
		return n == 2
	case "few":
		mod10 := int(n) % 10
		mod100 := int(n) % 100
		return mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)
	case "many":
		mod10 := int(n) % 10
		mod100 := int(n) % 100
		return mod10 == 0 || mod10 >= 5 || (mod100 >= 11 && mod100 <= 19)
	case "other":
		return true
	default:
		return false
	}
}

// renderCaseValue 渲染 case 值
func renderCaseValue(node ast.Node, count any, ctx *Context) (string, error) {
	switch n := node.(type) {
	case *ast.Text:
		return n.Value, nil
	case *ast.Placeholder:
		return ctx.Render(n)
	case *ast.Message:
		var parts []string
		for _, child := range n.Parts {
			s, err := renderCaseValue(child, count, ctx)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, ""), nil
	default:
		return "", fmt.Errorf("unsupported node type in case: %T", node)
	}
}
