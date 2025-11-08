package icu

import (
	"fmt"
	"time"

	"go-slim.dev/icu/ast"
	"go-slim.dev/icu/locales"
	"go-slim.dev/icu/util"
)

// TimeFormatter 时间格式化器
type TimeFormatter struct{}

// Format 实现时间格式化
func (f *TimeFormatter) Format(ctx *Context, p *ast.Placeholder) (string, error) {
	t, err := util.ParseTime(ctx.GetVariable, p.Name)
	if err != nil {
		return "", fmt.Errorf("time formatter: %w", err)
	}

	style := util.GetStringOption(p.Options, "style", StyleMedium)
	timeStyle := util.GetStringOption(p.Options, "timeStyle", style)
	locale := ctx.Locale()

	if tz := util.GetStringOption(p.Options, "timeZone", ""); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			t = t.In(loc)
		}
	}

	provider := locales.GetProvider(locale)
	hour12 := util.GetBoolOption(p.Options, "hour12", provider.DefaultHour12())
	hourCycle := util.GetStringOption(p.Options, "hourCycle", "")
	if hourCycle != "" {
		switch hourCycle {
		case "h11", "h12":
			hour12 = true
		case "h23", "h24":
			hour12 = false
		}
	}

	tzName := util.GetStringOption(p.Options, "timeZoneName", "short")
	tz, _ := t.Zone()

	var tzDisplay string
	if tzName == "short" {
		tzDisplay = tz
	} else {
		tzDisplay = provider.GetTimeZoneName(tz)
	}

	return provider.FormatTimeWithOptions(t, timeStyle, hour12, tzDisplay), nil
}
