package ast

import (
	"fmt"
	"strconv"
	"strings"
)

// Parser 表示 ICU 消息解析器
type Parser struct {
	input string
	pos   int
}

// NewParser 创建一个新的解析器实例
func NewParser(input string) *Parser {
	return &Parser{input: input}
}

// Parse 解析输入字符串为 AST
func (p *Parser) Parse() (*Message, error) {
	msg := &Message{}
	var parts []Node

	for p.pos < len(p.input) {
		// 跳过空白字符
		p.skipWhitespace()
		if p.pos >= len(p.input) {
			break
		}

		// 检查是否是占位符
		if p.peek() == '{' {
			placeholder, err := p.parsePlaceholder()
			if err != nil {
				return nil, err
			}
			parts = append(parts, placeholder)
		} else {
			// 否则是普通文本
			text, err := p.parseText()
			if err != nil {
				return nil, err
			}
			parts = append(parts, text)
		}
	}

	msg.Parts = parts
	return msg, nil
}

// parsePlaceholder 解析占位符，格式为 {name, type, args...}
func (p *Parser) parsePlaceholder() (*Placeholder, error) {
	if p.peek() != '{' {
		return nil, p.errorf("expected '{' at position %d", p.pos)
	}
	p.pos++ // 跳过 '{'

	// 解析占位符名称
	name, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	placeholder := &Placeholder{
		Name:    name,
		Options: make(map[string]interface{}),
	}

	// 检查是否有更多内容
	p.skipWhitespace()
	if p.pos >= len(p.input) {
		return nil, p.errorf("unexpected end of input in placeholder")
	}

	// 如果不是 '}'，则继续解析类型和参数
	if p.peek() != '}' {
		if p.peek() != ',' {
			return nil, p.errorf("expected ',' or '}' after placeholder name")
		}
		p.pos++ // 跳过 ','

		// 解析类型
		p.skipWhitespace()
		if p.pos >= len(p.input) {
			return nil, p.errorf("unexpected end of input after comma")
		}

		// 检查是否是特殊类型（plural, select, number 等）
		if isLetter(p.peek()) {
			placeholder.Type, err = p.parseIdentifier()
			if err != nil {
				return nil, err
			}

			// 根据类型解析不同的内容
			switch placeholder.Type {
			case "plural", "selectordinal":
				err = p.parsePluralOrSelect(placeholder)
			case "select":
				err = p.parseSelect(placeholder)
			case "number", "date", "time":
				err = p.parseSimpleFormat(placeholder)
			default:
				err = p.parseCustomFunction(placeholder)
			}

			if err != nil {
				return nil, err
			}
		} else {
			// 简单格式，没有类型
			arg, err := p.parseArgument()
			if err != nil {
				return nil, err
			}
			placeholder.Args = append(placeholder.Args, arg)
		}

		// 解析其他参数和选项
		for p.pos < len(p.input) {
			p.skipWhitespace()
			if p.peek() == '}' {
				break
			}

			if p.peek() == ',' {
				p.pos++
				p.skipWhitespace()
			}

			// 检查是否是键值对选项
			if p.lookaheadIsOption() {
				key, value, err := p.parseOption()
				if err != nil {
					return nil, err
				}
				placeholder.Options[key] = value
			} else {
				// 否则是位置参数
				arg, err := p.parseArgument()
				if err != nil {
					return nil, err
				}
				placeholder.Args = append(placeholder.Args, arg)
			}
		}
	}

	if p.pos >= len(p.input) || p.input[p.pos] != '}' {
		return nil, p.errorf("expected '}' at position %d", p.pos)
	}
	p.pos++ // 跳过 '}'

	return placeholder, nil
}

// parsePluralOrSelect 解析 plural 或 selectordinal 类型的占位符
func (p *Parser) parsePluralOrSelect(ph *Placeholder) error {
	// 解析偏移量（如果有）
	p.skipWhitespace()
	if p.pos < len(p.input) && p.peek() == ',' {
		p.pos++ // 跳过 ','
		p.skipWhitespace()

		// 检查是否是 offset 选项
		if p.pos+6 <= len(p.input) && p.input[p.pos:p.pos+6] == "offset" {
			p.pos += 6 // 跳过 'offset'
			p.skipWhitespace()

			if p.pos >= len(p.input) || p.peek() != ':' {
				return p.errorf("expected ':' after 'offset'")
			}
			p.pos++ // 跳过 ':'
			p.skipWhitespace()

			offsetStr, err := p.parseNumber()
			if err != nil {
				return err
			}

			offset, err := strconv.Atoi(offsetStr)
			if err != nil {
				return p.errorf("invalid offset value: %v", err)
			}

			ph.Options["offset"] = offset

			// 跳过可选的逗号
			p.skipWhitespace()
			if p.pos < len(p.input) && p.peek() == ',' {
				p.pos++
				p.skipWhitespace()
			}
		}
	}

	// 解析 cases
	return p.parseCases(ph)
}

// parseSelect 解析 select 类型的占位符
func (p *Parser) parseSelect(ph *Placeholder) error {
	// 跳过可选的逗号
	p.skipWhitespace()
	if p.pos < len(p.input) && p.peek() == ',' {
		p.pos++
		p.skipWhitespace()
	}

	return p.parseCases(ph)
}

// parseCases 解析 plural/select 的 cases
func (p *Parser) parseCases(ph *Placeholder) error {
	for p.pos < len(p.input) {
		p.skipWhitespace()

		// 检查是否还有更多 cases
		if p.peek() == '}' {
			break
		}

		// 解析选择器
		selector, explicit, err := p.parseSelector()
		if err != nil {
			return err
		}

		// 解析 case 内容
		p.skipWhitespace()
		if p.pos >= len(p.input) || p.peek() != '{' {
			return p.errorf("expected '{' after selector")
		}

		// 解析 case 内容
		caseContent, err := p.parseCaseContent()
		if err != nil {
			return err
		}

		// 添加到 cases 列表
		ph.Cases = append(ph.Cases, &Case{
			Selector: selector,
			Explicit: explicit,
			Value:    caseContent,
		})

		p.skipWhitespace()
	}

	return nil
}

// parseSimpleFormat 解析 number/date/time 等简单格式的占位符
func (p *Parser) parseSimpleFormat(ph *Placeholder) error {
	// 跳过可选的逗号
	p.skipWhitespace()
	if p.pos < len(p.input) && p.peek() == ',' {
		p.pos++
		p.skipWhitespace()

		// 解析格式字符串
		format, err := p.parseString()
		if err != nil {
			return err
		}
		ph.Args = append(ph.Args, format)

		// 解析选项
		for p.pos < len(p.input) && p.peek() == ',' {
			p.pos++ // 跳过 ','
			p.skipWhitespace()

			if p.pos >= len(p.input) {
				break
			}

			// 解析键值对选项
			key, value, err := p.parseOption()
			if err != nil {
				return err
			}
			ph.Options[key] = value
		}
	}

	return nil
}

// parseCustomFunction 解析自定义函数
func (p *Parser) parseCustomFunction(ph *Placeholder) error {
	// 解析参数和选项
	for p.pos < len(p.input) && p.peek() != '}' {
		p.skipWhitespace()

		if p.peek() == ',' {
			p.pos++ // 跳过 ','
			p.skipWhitespace()
		}

		if p.pos >= len(p.input) {
			break
		}

		// 检查是否是键值对选项
		if isLetter(p.peek()) && p.lookaheadIsOption() {
			key, value, err := p.parseOption()
			if err != nil {
				return err
			}
			ph.Options[key] = value
		} else {
			// 否则是位置参数
			arg, err := p.parseArgument()
			if err != nil {
				return err
			}
			ph.Args = append(ph.Args, arg)
		}
	}

	return nil
}

// parseCaseContent 解析 case 的内容
func (p *Parser) parseCaseContent() (Node, error) {
	if p.peek() != '{' {
		return nil, p.errorf("expected '{' at position %d", p.pos)
	}

	p.pos++ // 跳过 '{'
	start := p.pos
	braces := 1

	// 查找匹配的 '}'
	for p.pos < len(p.input) && braces > 0 {
		if p.input[p.pos] == '{' {
			braces++
		} else if p.input[p.pos] == '}' {
			braces--
		}
		p.pos++
	}

	if braces > 0 {
		return nil, p.errorf("unclosed '{' in case content")
	}

	// 提取内容并递归解析
	content := p.input[start : p.pos-1]
	subParser := NewParser(content)
	node, err := subParser.Parse()
	if err != nil {
		return nil, err
	}

	// 如果只有一个部分，直接返回该部分
	if len(node.Parts) == 1 {
		return node.Parts[0], nil
	}

	// 否则返回一个包含所有部分的 Text 节点
	// 这里可以根据需要调整，可能需要更复杂的结构来表示嵌套内容
	var text string
	for _, part := range node.Parts {
		if t, ok := part.(*Text); ok {
			text += t.Value
		} else {
			// 对于非文本节点，转换为字符串表示
			text += part.String()
		}
	}

	return &Text{Value: text}, nil
}

// parseOption 解析键值对选项（key:value）
func (p *Parser) parseOption() (string, interface{}, error) {
	// 解析键
	key, err := p.parseIdentifier()
	if err != nil {
		return "", nil, err
	}

	p.skipWhitespace()

	// 检查是否有冒号
	if p.pos >= len(p.input) || p.peek() != ':' {
		return "", nil, p.errorf("expected ':' after option key")
	}
	p.pos++ // 跳过 ':'

	p.skipWhitespace()

	// 解析值
	var value interface{}
	if p.pos >= len(p.input) {
		return "", nil, p.errorf("unexpected end of input in option value")
	}

	switch {
	case p.peek() == '"':
		// 字符串值
		str, err := p.parseString()
		if err != nil {
			return "", nil, err
		}
		value = str
	case isDigit(p.peek()) || (p.peek() == '-' && p.pos+1 < len(p.input) && isDigit(p.input[p.pos+1])):
		// 数字值
		number, err := p.parseNumber()
		if err != nil {
			return "", nil, err
		}
		// 尝试解析为整数
		if i, err := strconv.Atoi(number); err == nil {
			value = i
		} else {
			// 否则解析为浮点数
			f, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return "", nil, p.errorf("invalid number: %s", number)
			}
			value = f
		}
	case p.peek() == 't' || p.peek() == 'f':
		// 布尔值
		if p.pos+3 <= len(p.input) && p.input[p.pos:p.pos+4] == "true" {
			value = true
			p.pos += 4
		} else if p.pos+4 <= len(p.input) && p.input[p.pos:p.pos+5] == "false" {
			value = false
			p.pos += 5
		} else {
			return "", nil, p.errorf("invalid boolean value")
		}
	default:
		// 其他情况作为字符串处理
		ident, err := p.parseIdentifier()
		if err != nil {
			return "", nil, err
		}
		value = ident
	}

	return key, value, nil
}

// parseArgument 解析参数
func (p *Parser) parseArgument() (string, error) {
	p.skipWhitespace()

	if p.pos >= len(p.input) {
		return "", p.errorf("unexpected end of input in argument")
	}

	switch {
	case p.peek() == '"':
		// 字符串参数
		return p.parseString()
	case isLetter(p.peek()):
		// 标识符参数
		return p.parseIdentifier()
	case isDigit(p.peek()) || (p.peek() == '-' && p.pos+1 < len(p.input) && isDigit(p.input[p.pos+1])):
		// 数字参数
		return p.parseNumber()
	default:
		return "", p.errorf("unexpected character in argument: %c", p.peek())
	}
}

// parseString 解析带引号的字符串
func (p *Parser) parseString() (string, error) {
	if p.peek() != '"' {
		return "", p.errorf(`expected '"'`)
	}

	p.pos++ // 跳过开头的 '"'
	start := p.pos
	var result strings.Builder

	for p.pos < len(p.input) && p.input[p.pos] != '"' {
		if p.input[p.pos] == '\\' {
			// 处理转义字符
			if p.pos+1 >= len(p.input) {
				return "", p.errorf("unterminated escape sequence")
			}
			result.WriteString(p.input[start:p.pos])
			result.WriteByte(p.input[p.pos+1])
			p.pos += 2
			start = p.pos
		} else {
			p.pos++
		}
	}

	if p.pos >= len(p.input) || p.input[p.pos] != '"' {
		return "", p.errorf("unterminated string")
	}

	result.WriteString(p.input[start:p.pos])
	p.pos++ // 跳过结尾的 '"'

	return result.String(), nil
}

// parseIdentifier 解析标识符
func (p *Parser) parseIdentifier() (string, error) {
	if !isLetter(p.peek()) {
		return "", p.errorf("expected identifier")
	}

	start := p.pos
	for p.pos < len(p.input) && (isLetter(p.peek()) || isDigit(p.peek()) || p.peek() == '_' || p.peek() == '-') {
		p.pos++
	}

	return p.input[start:p.pos], nil
}

// parseNumber 解析数字
func (p *Parser) parseNumber() (string, error) {
	start := p.pos

	// 处理符号
	if p.peek() == '-' || p.peek() == '+' {
		p.pos++
	}

	// 解析整数部分
	for p.pos < len(p.input) && isDigit(p.peek()) {
		p.pos++
	}

	// 解析小数部分
	if p.pos < len(p.input) && p.peek() == '.' {
		p.pos++
		for p.pos < len(p.input) && isDigit(p.peek()) {
			p.pos++
		}
	}

	// 解析指数部分
	if p.pos < len(p.input) && (p.peek() == 'e' || p.peek() == 'E') {
		p.pos++
		if p.pos < len(p.input) && (p.peek() == '+' || p.peek() == '-') {
			p.pos++
		}
		for p.pos < len(p.input) && isDigit(p.peek()) {
			p.pos++
		}
	}

	if p.pos == start {
		return "", p.errorf("expected number")
	}

	return p.input[start:p.pos], nil
}

// parseSelector 解析选择器（用于 plural/select）
func (p *Parser) parseSelector() (string, bool, error) {
	p.skipWhitespace()

	if p.pos >= len(p.input) {
		return "", false, p.errorf("unexpected end of input in selector")
	}

	// 检查是否是显式选择器（以 = 开头的数字）
	if p.peek() == '=' && p.pos+1 < len(p.input) && isDigit(p.input[p.pos+1]) {
		p.pos++ // 跳过 '='
		number, err := p.parseNumber()
		if err != nil {
			return "", false, err
		}
		return "=" + number, true, nil
	}

	// 否则解析为标识符
	selector, err := p.parseIdentifier()
	if err != nil {
		return "", false, err
	}

	return selector, false, nil
}

// skipWhitespace 跳过空白字符
func (p *Parser) skipWhitespace() {
	for p.pos < len(p.input) && isWhitespace(p.peek()) {
		p.pos++
	}
}

// lookaheadIsOption 检查当前位置是否看起来像选项（key:value）
func (p *Parser) lookaheadIsOption() bool {
	// 保存当前位置
	savePos := p.pos
	defer func() { p.pos = savePos }()

	// 尝试解析标识符
	_, err := p.parseIdentifier()
	if err != nil {
		return false
	}

	p.skipWhitespace()

	// 检查后面是否有冒号
	return p.pos < len(p.input) && p.peek() == ':'
}

// peek 查看当前字符，不移动位置
func (p *Parser) peek() byte {
	if p.pos >= len(p.input) {
		return 0
	}
	return p.input[p.pos]
}

// errorf 创建一个格式化的错误
func (p *Parser) errorf(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

// isWhitespace 检查是否是空白字符
func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// isLetter 检查是否是字母
func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isDigit 检查是否是数字
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// parseText 解析普通文本
func (p *Parser) parseText() (*Text, error) {
	start := p.pos
	var text strings.Builder

	for p.pos < len(p.input) && p.peek() != '{' {
		if p.peek() == '}' {
			return nil, p.errorf("unexpected '}' in text")
		}

		// 处理转义的 { 和 }
		if p.peek() == '\\' && p.pos+1 < len(p.input) && (p.input[p.pos+1] == '{' || p.input[p.pos+1] == '}') {
			text.WriteString(p.input[start:p.pos])
			text.WriteByte(p.input[p.pos+1]) // 添加转义后的字符
			p.pos += 2
			start = p.pos
		} else {
			p.pos++
		}
	}

	text.WriteString(p.input[start:p.pos])
	return &Text{Value: text.String()}, nil
}
