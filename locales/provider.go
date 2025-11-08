package locales

import (
	"time"

	"golang.org/x/text/language"
)

// LanguageProvider 语言提供者接口
type LanguageProvider interface {
	GetCurrencyName(currencyCode string, loc language.Tag) string
	GetNarrowSymbol(currencyCode string) string
	FormatDate(t time.Time, style string) string
	FormatTime(t time.Time, style string, hour12 bool) string
	FormatRelativeTime(t time.Time, showTime bool) string
	GetTimeZoneName(tz string) string
	DefaultHour12() bool
	FormatTimeWithOptions(t time.Time, style string, hour12 bool, tzDisplay string) string
	GetOrdinal(number int) string
}
