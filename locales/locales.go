package locales

import (
	"go-slim.dev/icu/locales/de"
	"go-slim.dev/icu/locales/en"
	"go-slim.dev/icu/locales/es"
	"go-slim.dev/icu/locales/fr"
	"go-slim.dev/icu/locales/it"
	"go-slim.dev/icu/locales/ja"
	"go-slim.dev/icu/locales/ko"
	"go-slim.dev/icu/locales/pt"
	"go-slim.dev/icu/locales/ru"
	"go-slim.dev/icu/locales/zh"
	"golang.org/x/text/language"
)

var providers = map[string]LanguageProvider{
	"zh": new(zh.Provider),
	"en": new(en.Provider),
	"es": new(es.Provider),
	"fr": new(fr.Provider),
	"de": new(de.Provider),
	"it": new(it.Provider),
	"pt": new(pt.Provider),
	"ru": new(ru.Provider),
	"ja": new(ja.Provider),
	"ko": new(ko.Provider),
}

// GetProvider 根据语言标签获取语言提供者
func GetProvider(loc language.Tag) LanguageProvider {
	base, _ := loc.Base()
	if provider, ok := providers[base.String()]; ok {
		return provider
	}
	return providers["en"]
}
