package icu

import (
	"context"
	"fmt"
	"strings"

	"go-slim.dev/icu/ast"
	"golang.org/x/text/language"
)

// Renderer 负责将解析后的消息渲染为字符串
type Renderer struct {
	ctx *Context
}

// NewRenderer 创建一个新的渲染器实例
// 参数:
//   - tag: 语言标签，用于本地化
//
// 返回值:
//   - *Renderer: 新的渲染器实例
func NewRenderer(tag language.Tag) *Renderer {
	ctx := NewContext(tag, nil)
	return &Renderer{ctx: ctx}
}

// Context 返回渲染器使用的格式化上下文
//
// 返回值:
//   - *FormatContext: 当前渲染器使用的格式化上下文
func (r *Renderer) Context() *Context {
	return r.ctx
}

// Render 渲染消息为字符串
// 参数:
//   - ctx: 上下文，可以用于传递超时等控制信息
//   - msg: 要渲染的消息
//   - variables: 变量映射，用于替换消息中的占位符
//
// 返回值:
//   - string: 渲染后的字符串
//   - error: 渲染过程中发生的错误
func (r *Renderer) Render(ctx context.Context, msg *ast.Message, variables map[string]any) (string, error) {
	if msg == nil {
		return "", nil
	}

	// 创建新的格式化上下文，继承现有配置但使用新的变量
	formatCtx := r.ctx.WithVariables(variables)

	// 渲染消息的各个部分
	var result strings.Builder
	for _, part := range msg.Parts {
		rendered, err := r.renderNode(part, formatCtx)
		if err != nil {
			return "", err
		}
		result.WriteString(rendered)
	}

	return result.String(), nil
}

// renderNode 渲染单个节点
func (r *Renderer) renderNode(node ast.Node, ctx *Context) (string, error) {
	switch n := node.(type) {
	case *ast.Text:
		return r.renderText(n)
	case *ast.Placeholder:
		return r.renderPlaceholder(n, ctx)
	default:
		return "", fmt.Errorf("unsupported node type: %T", node)
	}
}

// renderText 渲染文本节点
func (r *Renderer) renderText(text *ast.Text) (string, error) {
	return text.Value, nil
}

// renderPlaceholder 渲染一个占位符节点
func (r *Renderer) renderPlaceholder(placeholder *ast.Placeholder, ctx *Context) (string, error) {
	// 创建新的格式化上下文，合并变量
	renderCtx := ctx.WithVariables(map[string]interface{}{placeholder.Name: nil})

	// 使用 FormatContext 的 Render 方法渲染占位符
	return renderCtx.Render(placeholder)
}

// RegisterSpecialFormatter 注册一个特殊格式化器
// 用于处理带有类型和选项的复杂占位符
//
// 参数:
//   - name: 格式化器名称
//   - formatter: 特殊格式化器实例
//
// 返回值:
//   - *Renderer: 返回当前渲染器实例，支持链式调用
func (r *Renderer) RegisterSpecialFormatter(name string, formatter SpecialFormatter) *Renderer {
	r.ctx.SetSpecialFormatter(name, formatter)
	return r
}

// SetSimpleFormatter 设置简单格式化器
// 用于处理没有类型和选项的简单占位符
//
// 参数:
//   - formatter: 简单格式化器实例
//
// 返回值:
//   - *Renderer: 返回当前渲染器实例，支持链式调用
func (r *Renderer) SetSimpleFormatter(formatter SimpleFormatter) *Renderer {
	r.ctx.SetSimpleFormatter(formatter)
	return r
}

// SetUnknownFormatter 设置位置类型的格式化器
// 当找不到指定类型的特殊格式化器时使用
//
// 参数:
//   - formatter: 默认格式化器实例
//
// 返回值:
//   - *Renderer: 返回当前渲染器实例，支持链式调用
func (r *Renderer) SetUnknownFormatter(formatter SpecialFormatter) *Renderer {
	r.ctx.SetUnknownFormatter(formatter)
	return r
}
