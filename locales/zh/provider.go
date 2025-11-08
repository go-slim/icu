package zh

import (
	"fmt"
	"time"

	"golang.org/x/text/language"
)

// Provider 中文语言提供者
type Provider struct{}

// GetCurrencyName 获取货币的中文名称
func (p *Provider) GetCurrencyName(currencyCode string, loc language.Tag) string {
	switch currencyCode {
	case "CNY":
		return "人民币"
	case "USD":
		return "美元"
	case "EUR":
		return "欧元"
	case "JPY":
		return "日元"
	case "GBP":
		return "英镑"
	case "KRW":
		return "韩元"
	case "HKD":
		return "港币"
	case "TWD":
		return "新台币"
	case "SGD":
		return "新加坡元"
	case "CAD":
		return "加拿大元"
	case "AUD":
		return "澳大利亚元"
	case "CHF":
		return "瑞士法郎"
	case "INR":
		return "印度卢比"
	default:
		return currencyCode
	}
}

// GetNarrowSymbol 获取简化的货币符号
func (p *Provider) GetNarrowSymbol(currencyCode string) string {
	switch currencyCode {
	case "CNY":
		return "¥"
	case "JPY":
		return "¥"
	case "KRW":
		return "₩"
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "INR":
		return "₹"
	default:
		return currencyCode
	}
}

// FormatDate 中文日期格式化
func (p *Provider) FormatDate(t time.Time, style string) string {
	switch style {
	case "short":
		return t.Format("2006/1/2")
	case "medium":
		return t.Format("2006年1月2日")
	case "long":
		return t.Format("2006年1月2日 星期一")
	case "full":
		return t.Format("2006年1月2日 星期一")
	default:
		return t.Format("2006-01-02")
	}
}

// FormatTime 中文时间格式化
func (p *Provider) FormatTime(t time.Time, style string, hour12 bool) string {
	switch style {
	case "short":
		if hour12 {
			return t.Format("下午3:04")
		}
		return t.Format("15:04")
	case "medium", "long":
		if hour12 {
			return t.Format("下午3:04:05")
		}
		return t.Format("15:04:05")
	case "full":
		tz, _ := t.Zone()
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("下午3:04:05"), tz)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tz)
	default:
		return t.Format("15:04:05")
	}
}

// FormatRelativeTime 中文相对时间格式化
func (p *Provider) FormatRelativeTime(t time.Time, showTime bool) string {
	now := time.Now()
	diff := now.Sub(t)

	if diff < 0 {
		diff = -diff
		if diff < time.Minute {
			return "即将"
		} else if diff < time.Hour {
			minutes := int(diff.Minutes())
			return fmt.Sprintf("%d分钟后", minutes)
		} else if diff < 24*time.Hour {
			hours := int(diff.Hours())
			return fmt.Sprintf("%d小时后", hours)
		} else if diff < 7*24*time.Hour {
			days := int(diff.Hours() / 24)
			return fmt.Sprintf("%d天后", days)
		} else {
			weeks := int(diff.Hours() / (7 * 24))
			return fmt.Sprintf("%d周后", weeks)
		}
	}

	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		return fmt.Sprintf("%d分钟前", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		return fmt.Sprintf("%d小时前", hours)
	} else if diff < 7*24*time.Hour {
		days := int(diff.Hours() / 24)
		if days == 1 {
			if showTime {
				return fmt.Sprintf("昨天 %s", t.Format("15:04"))
			}
			return "昨天"
		}
		if showTime {
			return fmt.Sprintf("%d天前 %s", days, t.Format("15:04"))
		}
		return fmt.Sprintf("%d天前", days)
	} else {
		weeks := int(diff.Hours() / (7 * 24))
		if weeks < 4 {
			if showTime {
				return fmt.Sprintf("%d周前 %s", weeks, t.Format("1月2日 15:04"))
			}
			return fmt.Sprintf("%d周前", weeks)
		}

		if showTime {
			return t.Format("1月2日 15:04")
		}
		return t.Format("1月2日")
	}
}

// GetTimeZoneName 中文时区名称
func (p *Provider) GetTimeZoneName(tz string) string {
	switch tz {
	case "CST":
		return "中国标准时间"
	case "PST":
		return "太平洋标准时间"
	case "EST":
		return "东部标准时间"
	case "GMT":
		return "格林尼治标准时间"
	case "UTC":
		return "协调世界时"
	default:
		return tz
	}
}

// DefaultHour12 中文默认使用24小时制
func (p *Provider) DefaultHour12() bool {
	return false
}

// FormatTimeWithOptions 中文时间格式化（带选项）
func (p *Provider) FormatTimeWithOptions(t time.Time, style string, hour12 bool, tzDisplay string) string {
	switch style {
	case "short":
		if hour12 {
			return t.Format("下午3:04")
		}
		return t.Format("15:04")
	case "medium":
		if hour12 {
			return t.Format("下午3:04:05")
		}
		return t.Format("15:04:05")
	case "long":
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("下午3:04:05"), tzDisplay)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tzDisplay)
	case "full":
		if hour12 {
			return fmt.Sprintf("%s %s", t.Format("下午3:04:05"), tzDisplay)
		}
		return fmt.Sprintf("%s %s", t.Format("15:04:05"), tzDisplay)
	default:
		return t.Format("15:04:05")
	}
}

// GetOrdinal 中文序数词
func (p *Provider) GetOrdinal(number int) string {
	return fmt.Sprintf("第%d", number)
}
