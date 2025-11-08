package icu

import (
	"go-slim.dev/icu/ast"
	"golang.org/x/text/language"
)

var rdr *Renderer

// 常用常量
const (
	StyleShort  = "short"
	StyleMedium = "medium"
	StyleLong   = "long"
	StyleFull   = "full"
)

// 格式化类型
const (
	FormatTypeNumber   = "number"
	FormatTypeDate     = "date"
	FormatTypeTime     = "time"
	FormatTypePlural   = "plural"
	FormatTypeSelect   = "select"
	FormatTypeOrdinal  = "ordinal"
	FormatTypeDuration = "duration"
)

func Parse(input string) (*ast.Message, error) {
	return ast.Parse(input)
}

func New(tag language.Tag) *Renderer {
	ctx := NewContext(tag, nil)
	for name, formatter := range DefaultFormatters() {
		ctx.SetSpecialFormatter(name, formatter)
	}
	return &Renderer{ctx}
}
