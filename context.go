package icu

import (
	"fmt"
	"maps"

	"go-slim.dev/icu/ast"
	"golang.org/x/text/language"
)

// Context 包含格式化过程中需要的上下文信息
// 用于在格式化 Placeholder 时提供必要的环境和配置
type Context struct {
	// parent 指向父级上下文，用于实现继承
	// 当在当前上下文中找不到变量时，会向上查找父级上下文
	parent *Context

	// locale 指定区域设置，用于本地化格式化
	// 使用 language.Tag 类型表示 BCP 47 语言标签
	// 例如：language.Chinese, language.English 等
	// 可以使用 language.MustParse 从字符串创建，如：language.MustParse("zh-CN")
	locale language.Tag

	// variables 存储格式化过程中用到的变量
	// 键是变量名，值是变量值
	// 例如：{"count": 42, "name": "张三"}
	variables map[string]any

	// specialFormatters 存储特殊格式化器
	specialFormatters map[string]SpecialFormatter

	// simpleFormatter 存储默认的简单格式化器
	simpleFormatter SimpleFormatter

	// unknownFormatter 存储未知类型的格式化器
	unknownFormatter SpecialFormatter
}

// NewContext 创建并初始化一个新的格式化上下文
//
// 参数:
//   - locale: 区域设置，使用 language.Tag 类型
//   - parent: 可选的父级上下文，用于实现继承
//
// 返回值:
//   - *FormatContext: 初始化后的格式化上下文
//
// 示例:
//
//	ctx := NewContext(language.Chinese, nil)
//	// 或者
//	ctx := NewContext(language.MustParse("zh-CN"), nil)
//	ctx = ctx.WithVariables(map[string]interface{}{})
func NewContext(locale language.Tag, parent *Context) *Context {
	if locale == (language.Tag{}) {
		locale = language.English
	}

	return &Context{
		parent:            parent,
		locale:            locale,
		variables:         make(map[string]any),
		specialFormatters: make(map[string]SpecialFormatter),
	}
}

// Locale 返回当前上下文的区域设置
func (c *Context) Locale() language.Tag {
	if c == nil {
		return language.Und
	}
	return c.locale
}

// GetVariable 获取指定名称的变量值，支持从父级上下文继承
func (c *Context) GetVariable(name string) (any, bool) {
	if c == nil {
		return nil, false
	}

	// 首先在当前上下文中查找
	if val, exists := c.variables[name]; exists {
		return val, true
	}

	// 如果当前上下文中没有，且存在父级上下文，则向上查找
	if c.parent != nil {
		return c.parent.GetVariable(name)
	}

	return nil, false
}

// SetSpecialFormatter 设置特殊格式化器
func (c *Context) SetSpecialFormatter(name string, formatter SpecialFormatter) *Context {
	if c.specialFormatters == nil {
		c.specialFormatters = make(map[string]SpecialFormatter)
	}
	c.specialFormatters[name] = formatter
	return c
}

// SetSimpleFormatter 设置简单格式化器
func (c *Context) SetSimpleFormatter(formatter SimpleFormatter) *Context {
	c.simpleFormatter = formatter
	return c
}

// SetUnknownFormatter 设置默认的格式化器
// 当找不到指定类型的特殊格式化器时使用
func (c *Context) SetUnknownFormatter(formatter SpecialFormatter) *Context {
	c.unknownFormatter = formatter
	return c
}

// GetSpecialFormatter 获取指定类型的特殊格式化器
func (c *Context) GetSpecialFormatter(typ string) SpecialFormatter {
	if c == nil {
		return nil
	}
	if formatter, exists := c.specialFormatters[typ]; exists {
		return formatter
	}
	if c.parent != nil {
		return c.parent.GetSpecialFormatter(typ)
	}
	return nil
}

// GetSimpleFormatter 获取简单格式化器
func (c *Context) GetSimpleFormatter() SimpleFormatter {
	if c == nil {
		return nil
	}
	if c.simpleFormatter != nil {
		return c.simpleFormatter
	}
	if c.parent != nil {
		return c.parent.GetSimpleFormatter()
	}
	return nil
}

// GetUnknownFormatter 获取位置类型的格式化器
// 如果当前上下文未设置，则从父级继承
func (c *Context) GetUnknownFormatter() SpecialFormatter {
	if c == nil {
		return nil
	}

	if c.unknownFormatter != nil {
		return c.unknownFormatter
	}

	if c.parent != nil {
		return c.parent.GetUnknownFormatter()
	}

	return nil
}

// WithVariables 创建一个新的 FormatContext，将当前上下文作为父级
// 新上下文只包含新增的变量，变量查找会通过父级链向上查找
//
// 参数:
//   - vars: 要添加或更新的变量字典
//
// 返回值:
//   - *FormatContext: 包含新变量的上下文实例，当前上下文作为其父级
//
// 示例:
//
//	newCtx := ctx.WithVariables(map[string]interface{}{"count": 42, "user": "张三"})
func (c *Context) WithVariables(vars map[string]any) *Context {
	if len(vars) == 0 {
		return c
	}

	// 创建新的上下文，继承当前上下文的区域设置和格式化器
	newCtx := NewContext(c.Locale(), c)

	// 复制变量到新上下文
	maps.Copy(newCtx.variables, vars)

	return newCtx
}

// Render 渲染占位符
func (c *Context) Render(p *ast.Placeholder) (string, error) {
	// 获取变量值
	_, exists := c.GetVariable(p.Name)
	if !exists {
		return "", fmt.Errorf("variable %s not found", p.Name)
	}

	// 处理特殊格式化器
	if p.Type != "" {
		// 获取格式化器（会检查父级）
		if formatter := c.GetSpecialFormatter(p.Type); formatter != nil {
			return formatter.Format(c, p)
		}

		// 如果找不到特殊格式化器，尝试使用默认格式化器
		if unknownFormatter := c.GetUnknownFormatter(); unknownFormatter != nil {
			return unknownFormatter.Format(c, p)
		}

		return "", fmt.Errorf("no formatter registered for type: %s", p.Type)
	}

	// 处理简单格式化器
	if simpleFormatter := c.GetSimpleFormatter(); simpleFormatter != nil {
		value, _ := c.GetVariable(p.Name)
		return simpleFormatter.Format(value)
	}

	// 默认行为：直接获取变量值并转换为字符串
	value, _ := c.GetVariable(p.Name)

	return fmt.Sprint(value), nil
}
