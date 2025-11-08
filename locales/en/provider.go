package en

import (
	"fmt"
	"time"

	"golang.org/x/text/language"
)

// Provider 英文语言提供者
type Provider struct{}

// GetCurrencyName 获取货币的英文名称
func (p *Provider) GetCurrencyName(currencyCode string, loc language.Tag) string {
	switch currencyCode {
	case "USD":
		return "US Dollar"
	case "EUR":
		return "Euro"
	case "GBP":
		return "British Pound"
	case "JPY":
		return "Japanese Yen"
	case "CNY":
		return "Chinese Yuan"
	case "CAD":
		return "Canadian Dollar"
	case "AUD":
		return "Australian Dollar"
	case "CHF":
		return "Swiss Franc"
	case "INR":
		return "Indian Rupee"
	case "KRW":
		return "Korean Won"
	default:
		return currencyCode
	}
}

// GetNarrowSymbol 获取简化的货币符号
func (p *Provider) GetNarrowSymbol(currencyCode string) string {
	switch currencyCode {
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "JPY":
		return "¥"
	case "CNY":
		return "¥"
	case "KRW":
		return "₩"
	case "INR":
		return "₹"
	default:
		return currencyCode
	}
}

// FormatDate 英文日期格式化
func (p *Provider) FormatDate(t time.Time, style string) string {
	switch style {
	case "short":
		return t.Format("1/2/2006")
	case "medium":
		return t.Format("Jan 2, 2006")
	case "long":
		return t.Format("Monday, January 2, 2006")
	case "full":
		return t.Format("Monday, January 2, 2006")
	default:
		return t.Format("2006-01-02")
	}
}

// FormatTime 英文时间格式化
func (p *Provider) FormatTime(t time.Time, style string, hour12 bool) string {
	switch style {
	case "short":
		if hour12 {
			return t.Format("3:04 PM")
		}
		return t.Format("15:04")
	case "medium", "long":
		if hour12 {
			return t.Format("3:04:05 PM")
		}
		return t.Format("15:04:05")
	case "full":
		tz, _ := t.Zone()
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("3:04:05 PM"), tz)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tz)
	default:
		return t.Format("15:04:05")
	}
}

// FormatRelativeTime 英文相对时间格式化
func (p *Provider) FormatRelativeTime(t time.Time, showTime bool) string {
	now := time.Now()
	diff := now.Sub(t)

	if diff < 0 {
		diff = -diff
		if diff < time.Minute {
			return "soon"
		} else if diff < time.Hour {
			minutes := int(diff.Minutes())
			return fmt.Sprintf("in %d minutes", minutes)
		} else if diff < 24*time.Hour {
			hours := int(diff.Hours())
			return fmt.Sprintf("in %d hours", hours)
		} else if diff < 7*24*time.Hour {
			days := int(diff.Hours() / 24)
			return fmt.Sprintf("in %d days", days)
		} else {
			weeks := int(diff.Hours() / (7 * 24))
			return fmt.Sprintf("in %d weeks", weeks)
		}
	}

	if diff < time.Minute {
		return "just now"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else if diff < 7*24*time.Hour {
		days := int(diff.Hours() / 24)
		if days == 1 {
			if showTime {
				return fmt.Sprintf("yesterday at %s", t.Format("3:04 PM"))
			}
			return "yesterday"
		}
		if showTime {
			return fmt.Sprintf("%d days ago at %s", days, t.Format("3:04 PM"))
		}
		return fmt.Sprintf("%d days ago", days)
	} else {
		weeks := int(diff.Hours() / (7 * 24))
		if weeks < 4 {
			if showTime {
				return fmt.Sprintf("%d weeks ago, %s", weeks, t.Format("Jan 2, 3:04 PM"))
			}
			if weeks == 1 {
				return "1 week ago"
			}
			return fmt.Sprintf("%d weeks ago", weeks)
		}

		if showTime {
			return t.Format("Jan 2, 3:04 PM")
		}
		return t.Format("Jan 2, 2006")
	}
}

// GetTimeZoneName 英文时区名称
func (p *Provider) GetTimeZoneName(tz string) string {
	switch tz {
	case "CST":
		return "China Standard Time"
	case "PST":
		return "Pacific Standard Time"
	case "EST":
		return "Eastern Standard Time"
	case "GMT":
		return "Greenwich Mean Time"
	case "UTC":
		return "Coordinated Universal Time"
	default:
		return tz
	}
}

// DefaultHour12 英文默认使用12小时制
func (p *Provider) DefaultHour12() bool {
	return true
}

// FormatTimeWithOptions 英文时间格式化（带选项）
func (p *Provider) FormatTimeWithOptions(t time.Time, style string, hour12 bool, tzDisplay string) string {
	switch style {
	case "short":
		if hour12 {
			return t.Format("3:04 PM")
		}
		return t.Format("15:04")
	case "medium":
		if hour12 {
			return t.Format("3:04:05 PM")
		}
		return t.Format("15:04:05")
	case "long":
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("3:04:05 PM"), tzDisplay)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tzDisplay)
	case "full":
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("3:04:05 PM"), tzDisplay)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tzDisplay)
	default:
		return t.Format("15:04:05")
	}
}

// GetOrdinal 英语序数词
func (p *Provider) GetOrdinal(number int) string {
	switch number % 100 {
	case 11, 12, 13:
		return fmt.Sprintf("%dth", number)
	default:
		switch number % 10 {
		case 1:
			return fmt.Sprintf("%dst", number)
		case 2:
			return fmt.Sprintf("%dnd", number)
		case 3:
			return fmt.Sprintf("%drd", number)
		default:
			return fmt.Sprintf("%dth", number)
		}
	}
}
