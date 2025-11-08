package icu

import (
	"fmt"
	"strconv"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/locales"
	"go-slim.dev/icu/util"
	"golang.org/x/text/language"
)

// NumberFormatter 数字格式化器
type NumberFormatter struct{}

// Format 实现数字格式化
func (f *NumberFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	value, exists := ctx.GetVariable(p.Name)
	if !exists {
		return "", fmt.Errorf("variable not found: %s", p.Name)
	}

	num, err := util.ParseNumber(value)
	if err != nil {
		return "", fmt.Errorf("invalid type: %v", err)
	}

	style := util.GetStringOption(p.Options, "style", "decimal")
	currency := util.GetStringOption(p.Options, "currency", "USD")
	useGrouping := util.GetBoolOption(p.Options, "useGrouping", true)
	minIntDigits := util.GetIntOption(p.Options, "minimumIntegerDigits", 1)
	minFracDigits := util.GetIntOption(p.Options, "minimumFractionDigits", -1)
	maxFracDigits := util.GetIntOption(p.Options, "maximumFractionDigits", -1)
	minSigDigits := util.GetIntOption(p.Options, "minimumSignificantDigits", -1)
	maxSigDigits := util.GetIntOption(p.Options, "maximumSignificantDigits", -1)

	opts := &numberOptions{
		style:                    style,
		currency:                 currency,
		currencyDisplay:          util.GetStringOption(p.Options, "currencyDisplay", "symbol"),
		useGrouping:              useGrouping,
		minimumIntegerDigits:     minIntDigits,
		minimumFractionDigits:    minFracDigits,
		maximumFractionDigits:    maxFracDigits,
		minimumSignificantDigits: minSigDigits,
		maximumSignificantDigits: maxSigDigits,
	}

	formatter := newNumberFormatter(ctx.Locale(), opts)

	switch style {
	case "currency":
		return formatter.FormatFloat(num.Float64()), nil
	case "percent":
		return formatter.FormatFloat(num.Float64() / 100), nil
	case "scientific":
		return formatScientific(num.Float64(), p.Options), nil
	default:
		return formatter.FormatFloat(num.Float64()), nil
	}
}

// numberOptions 数字格式化选项
type numberOptions struct {
	style                    string
	currency                 string
	currencyDisplay          string
	useGrouping              bool
	minimumIntegerDigits     int
	minimumFractionDigits    int
	maximumFractionDigits    int
	minimumSignificantDigits int
	maximumSignificantDigits int
}

// numberFormatter 数字格式化器
type numberFormatter struct {
	locale  language.Tag
	options *numberOptions
}

// newNumberFormatter 创建一个新的数字格式化器
func newNumberFormatter(locale language.Tag, opts *numberOptions) *numberFormatter {
	return &numberFormatter{
		locale:  locale,
		options: opts,
	}
}

func (nf *numberFormatter) FormatFloat(f float64) string {
	switch nf.options.style {
	case "currency":
		return nf.formatCurrency(f)
	case "percent":
		return nf.formatPercent(f)
	case "scientific":
		opts := map[string]any{
			"minimumFractionDigits": nf.options.minimumFractionDigits,
			"maximumFractionDigits": nf.options.maximumFractionDigits,
		}
		return formatScientific(f, opts)
	default:
		return nf.formatDecimal(f)
	}
}

func (nf *numberFormatter) formatCurrency(f float64) string {
	currency := nf.options.currency
	if currency == "" {
		currency = "USD"
	}
	currencyDisplay := nf.options.currencyDisplay
	if currencyDisplay == "" {
		currencyDisplay = "symbol"
	}

	provider := locales.GetProvider(nf.locale)

	switch currencyDisplay {
	case "code":
		return fmt.Sprintf("%s %.2f", currency, f)
	case "name":
		return fmt.Sprintf("%.2f %s", f, provider.GetCurrencyName(currency, nf.locale))
	case "narrowSymbol":
		currency = provider.GetNarrowSymbol(currency)
		fallthrough
	default:
		return fmt.Sprintf("%s%.2f", currency, f)
	}
}

func (nf *numberFormatter) formatPercent(f float64) string {
	maxFrac := nf.options.maximumFractionDigits
	if maxFrac <= 0 {
		maxFrac = 2
	}
	format := "%." + strconv.Itoa(maxFrac) + "f%%"
	return fmt.Sprintf(format, f*100)
}

func (nf *numberFormatter) formatDecimal(f float64) string {
	format := "%"
	if nf.options.useGrouping {
		format += ","
	}

	minFrac := nf.options.minimumFractionDigits
	maxFrac := nf.options.maximumFractionDigits

	if minFrac > 0 || maxFrac > 0 {
		if maxFrac <= 0 {
			maxFrac = minFrac
		}
		format += fmt.Sprintf(".%df", maxFrac)
	} else {
		format += "f"
	}

	return fmt.Sprintf(format, f)
}

func (nf *numberFormatter) FormatInt(i int64) string {
	return nf.FormatFloat(float64(i))
}

func (nf *numberFormatter) FormatUint(u uint64) string {
	return nf.FormatFloat(float64(u))
}

// formatScientific 格式化科学计数法
func formatScientific(f float64, options map[string]any) string {
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}

	if f == 0 {
		return "0.00E+00"
	}

	exp := 0
	for f >= 10.0 {
		f /= 10.0
		exp++
	}
	for f < 1.0 && f != 0 {
		f *= 10.0
		exp--
	}

	minFrac := 0
	if mf, ok := options["minimumFractionDigits"].(int); ok && mf > 0 {
		minFrac = mf
	}

	maxFrac := 2
	if mf, ok := options["maximumFractionDigits"].(int); ok && mf > 0 {
		maxFrac = mf
	}

	if minFrac > maxFrac {
		minFrac = maxFrac
	}

	format := fmt.Sprintf("%s%%.%dfE%+03d", sign, maxFrac, exp)
	return fmt.Sprintf(format, f)
}
