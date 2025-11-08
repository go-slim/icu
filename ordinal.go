package icu

import (
	"fmt"
	"strconv"
	"strings"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/locales"
	"go-slim.dev/icu/util"
	"golang.org/x/text/language"
)

// OrdinalFormatter 序数格式化器
type OrdinalFormatter struct{}

// Format 实现序数格式化
func (f *OrdinalFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	value, _ := ctx.GetVariable(p.Name)
	n, err := util.ToFloat64(value)
	if err != nil {
		return "", fmt.Errorf("ordinal formatter: %w", err)
	}

	locale := ctx.Locale()

	if len(p.Cases) == 0 {
		return toOrdinal(int(n), locale), nil
	}

	for _, c := range p.Cases {
		if matchPluralRule(c.Selector, n) {
			s, err := renderCaseValue(c.Value, n, ctx)
			if err != nil {
				return "", err
			}
			return strings.ReplaceAll(s, "#", strconv.Itoa(int(n))), nil
		}
	}

	return toOrdinal(int(n), locale), nil
}

// toOrdinal 将数字转换为序数词
func toOrdinal(number int, lang language.Tag) string {
	provider := locales.GetProvider(lang)
	return provider.GetOrdinal(number)
}
