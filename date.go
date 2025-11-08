package icu

import (
	"fmt"
	"time"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/locales"
	"go-slim.dev/icu/util"
	"golang.org/x/text/language"
)

// DateFormatter 日期时间格式化器
type DateFormatter struct{}

// Format 实现日期时间格式化
func (f *DateFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	t, err := util.ParseTime(ctx.GetVariable, p.Name)
	if err != nil {
		return "", fmt.Errorf("date formatter: %w", err)
	}

	formatType := util.GetStringOption(p.Options, "type", "datetime")
	style := util.GetStringOption(p.Options, "style", StyleMedium)
	locale := ctx.Locale()

	if tz := util.GetStringOption(p.Options, "timeZone", ""); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			t = t.In(loc)
		}
	}

	switch formatType {
	case "date":
		return f.formatDate(t, style, locale), nil
	case "time":
		return f.formatTime(t, style, locale), nil
	case "relative":
		showTime := util.GetBoolOption(p.Options, "showTime", false)
		return f.formatRelativeTime(t, showTime, locale), nil
	default:
		dateStr := f.formatDate(t, style, locale)
		timeStr := f.formatTime(t, style, locale)
		return fmt.Sprintf("%s %s", dateStr, timeStr), nil
	}
}

func (f *DateFormatter) formatDate(t time.Time, style string, locale language.Tag) string {
	provider := locales.GetProvider(locale)
	return provider.FormatDate(t, style)
}

func (f *DateFormatter) formatTime(t time.Time, style string, locale language.Tag) string {
	provider := locales.GetProvider(locale)
	hour12 := provider.DefaultHour12()
	return provider.FormatTime(t, style, hour12)
}

func (f *DateFormatter) formatRelativeTime(t time.Time, showTime bool, locale language.Tag) string {
	provider := locales.GetProvider(locale)
	return provider.FormatRelativeTime(t, showTime)
}
