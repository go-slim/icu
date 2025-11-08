package icu

import (
	"fmt"
	"strconv"
	"strings"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/util"
)

// DurationFormatter 时长格式化器
type DurationFormatter struct{}

// Format 实现时长格式化
func (f *DurationFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	value, _ := ctx.GetVariable(p.Name)
	d, ok := util.ToDuration(value)
	if !ok {
		return "", fmt.Errorf("duration formatter: invalid duration value: %v", value)
	}

	parts := make(map[string]int64)
	hours := int64(d.Hours())
	parts["hour"] = hours

	minutes := int64(d.Minutes()) - hours*60
	parts["minute"] = minutes

	seconds := int64(d.Seconds()) - parts["minute"]*60 - parts["hour"]*3600
	parts["second"] = seconds

	var result strings.Builder

	for _, c := range p.Cases {
		unit := strings.TrimSpace(c.Selector)
		if value, ok := parts[unit]; ok && value > 0 {
			s, err := renderCaseValue(c.Value, value, ctx)
			if err != nil {
				return "", err
			}
			s = strings.ReplaceAll(s, "#", strconv.FormatInt(value, 10))
			result.WriteString(s)
		}
	}

	if result.Len() == 0 {
		return d.String(), nil
	}

	return result.String(), nil
}
