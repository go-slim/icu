package fr

import (
	"fmt"
	"time"

	"golang.org/x/text/language"
)

// Provider 法语语言提供者
type Provider struct{}

func (p *Provider) GetCurrencyName(currencyCode string, loc language.Tag) string { return currencyCode }
func (p *Provider) GetNarrowSymbol(currencyCode string) string                   { return currencyCode }
func (p *Provider) FormatDate(t time.Time, style string) string                  { return t.Format("2006-01-02") }
func (p *Provider) FormatTime(t time.Time, style string, hour12 bool) string {
	return t.Format("15:04:05")
}
func (p *Provider) FormatRelativeTime(t time.Time, showTime bool) string {
	return "il y a quelque temps"
}
func (p *Provider) GetTimeZoneName(tz string) string { return tz }
func (p *Provider) DefaultHour12() bool              { return false }
func (p *Provider) FormatTimeWithOptions(t time.Time, style string, hour12 bool, tzDisplay string) string {
	return t.Format("15:04:05")
}
func (p *Provider) GetOrdinal(number int) string {
	if number == 1 {
		return fmt.Sprintf("%der", number)
	}
	return fmt.Sprintf("%dème", number)
}
