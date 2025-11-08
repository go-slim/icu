package ast

import (
	"fmt"
	"strings"
)

// Node 是所有 AST 节点必须实现的接口。
//
// 设计模式: 组合模式(Composite Pattern)
// 所有 AST 节点都实现这个接口，使得可以统一处理不同类型的节点。
// 这是 Go 语言中实现标记接口的常用模式。
type Node interface {
	node()
	// String 返回节点的字符串表示
	String() string
}

// Message 表示一个完整的 ICU 消息，可以包含多个部分。
//
// 语法规则: 消息 = 部分1 部分2 ... 部分N
// 每个部分可以是文本、占位符或函数调用。
//
// 示例:
//
//	你有 {count, plural, one {1 条消息} other {# 条消息}}
//
// 使用细节:
// - 是 AST 的根节点
// - 保持原始消息的结构和顺序
// - 支持嵌套的复杂表达式
// - 支持多语言本地化
//
// 设计模式: 组合模式中的容器(Composite)
type Message struct {
	Parts []Node // 消息的各个部分，按顺序存储
}

func (m *Message) node() {}

// String 返回消息的字符串表示
func (m *Message) String() string {
	var result string
	for _, part := range m.Parts {
		result += part.String()
	}
	return result
}

// Text 表示 ICU 消息中的纯文本片段
//
// 语法规则: 文本 = 任意Unicode字符(除了 '{' 和 '}' 需要转义)
//
// 示例:
//   - "你好, "
//   - "!"
//   - "<b>加粗</b>"
//
// 使用细节:
// - 原样输出，不做任何处理
// - 如果包含特殊字符 '{' 或 '}'，需要转义为 '{' 和 '}'
// - 支持多行文本
// - 保留原始空白字符
//
// 设计模式: 组合模式中的叶子节点(Leaf)
type Text struct {
	// Value 存储原始的文本内容
	// - 包含需要原样输出的字符串
	// - 不包含任何转义字符，转义字符应在解析时处理
	// - 保留原始的空格、换行等空白字符
	//
	// 示例 (输入 => 输出):
	//   - "你好, {name}!" => "你好, {name}!" (占位符原样保留)
	//   - "价格: {price, number, ::currency/CNY}" => "价格: {price, number, ::currency/CNY}"
	//   - "第一行\n第二行" => "第一行\n第二行" (保留换行符)
	//   - "<strong>重要</strong>" => "<strong>重要</strong>" (HTML标签原样输出)
	//   - "特殊字符: { } \\" => "特殊字符: { } \\" (特殊字符原样输出)
	Value string
}

func (t *Text) node() {}

// String 返回文本节点的字符串表示
func (t *Text) String() string {
	return t.Value
}

// Placeholder 表示消息中的一个占位符，可以是简单变量或复杂格式
//
// 语法规则: {参数名, 类型, 参数1, 参数2, 键1:值1, 键2:值2, 情况1 {值}, 情况2 {值}}
//
// 示例:
//   - 简单变量: {name}
//   - 带类型: {count, number}
//   - 带格式: {count, number, ::percent}
//   - 复数形式: {count, plural, one {1 条消息} other {# 条消息}}
//   - 选择器: {gender, select, male {他} female {她} other {他们}}
//
// 使用细节:
// - 参数名: 必填，要插入的变量名
// - 类型: 可选，如 number, date, time, plural, select 等
// - 位置参数: 按顺序传递的参数，如格式字符串、时区等
// - 命名参数: 键值对形式，如 offset:1
// - 分支情况: 用于 plural/select 等需要多分支选择的类型
//
// 设计模式: 组合模式中的组合节点(Composite)
type Placeholder struct {
	// Name 是占位符引用的变量名
	// - 必填字段，不能为空
	// - 格式应为有效的标识符(字母、数字、下划线，不以数字开头)
	// - 不区分大小写
	//
	// 示例 (输入 => 解析结果):
	//   - "{count}" => Name: "count"
	//   - "{userName}" => Name: "userName"
	//   - "{order_date}" => Name: "order_date"
	//   - "{1st_place}" => 错误: 不能以数字开头
	Name string

	// Type 指定占位符的类型
	// - 可选字段，空字符串表示简单变量
	// - 常见类型: "number", "date", "time", "plural", "select"
	// - 自定义类型也可以使用
	//
	// 示例 (输入 => 解析结果):
	//   - "{count, number}" => Type: "number"
	//   - "{when, date}" => Type: "date"
	//   - "{gender, select, ...}" => Type: "select"
	//   - "{count}" => Type: "" (空字符串)
	Type string

	// Args 是位置参数列表
	// - 参数按顺序传递
	// - 可以包含格式字符串、时区等
	// - 对于骨架格式，以 "::" 开头
	//
	// 示例 (输入 => 解析结果):
	//   - "{count, number, ::percent}" => Args: ["::percent"]
	//   - "{date, date, yyyy-MM-dd, Asia/Shanghai}" => Args: ["yyyy-MM-dd", "Asia/Shanghai"]
	//   - "{price, number, .00}" => Args: [".00"]
	//   - "{count, plural, ...}" => Args: [] (对于plural/select类型，参数放在Cases中)
	Args []string

	// Options 是命名参数集合
	// - 键值对形式
	// - 用于传递额外的格式化选项
	//
	// 示例 (输入 => 解析结果):
	//   - "{value, number, minFractionDigits:2}" => Options: {"minFractionDigits": 2}
	//   - "{value, number, style:currency, currency:CNY}" => Options: {"style":"currency", "currency":"CNY"}
	//   - "{count, plural, offset:1, ...}" => Options: {"offset": 1}
	//   - "{value, custom, mode:fast, precision:high}" => Options: {"mode":"fast", "precision":"high"}
	Options map[string]interface{}

	// Cases 用于条件分支
	// - 主要用于 plural 和 select 类型
	// - 每个 Case 包含一个选择器和对应的值
	// - 按顺序匹配，使用第一个匹配的 Case
	//
	// 示例 (输入 => 解析结果):
	//   - "{count, plural, one {1 条消息} other {# 条消息}}" =>
	//     Cases: [
	//       {Selector: "one", Value: Text{"1 条消息"}, Explicit: false},
	//       {Selector: "other", Value: Text{"# 条消息"}, Explicit: false}
	//     ]
	//   - "{gender, select, male {他} female {她} other {他们}}" =>
	//     Cases: [
	//       {Selector: "male", Value: Text{"他"}, Explicit: false},
	//       {Selector: "female", Value: Text{"她"}, Explicit: false},
	//       {Selector: "other", Value: Text{"他们"}, Explicit: false}
	//     ]
	//   - "{count, plural, =0 {没有消息} =1 {1 条消息} other {# 条消息}}" =>
	//     Cases: [
	//       {Selector: "=0", Value: Text{"没有消息"}, Explicit: true},
	//       {Selector: "=1", Value: Text{"1 条消息"}, Explicit: true},
	//       {Selector: "other", Value: Text{"# 条消息"}, Explicit: false}
	//     ]
	Cases []*Case
}

func (p *Placeholder) node() {}

// String 返回占位符的字符串表示
func (p *Placeholder) String() string {
	var builder strings.Builder
	builder.WriteString("{" + p.Name)

	if p.Type != "" {
		builder.WriteString(", " + p.Type)

		// 添加位置参数
		for _, arg := range p.Args {
			builder.WriteString(", " + arg)
		}

		// 添加选项
		for key, value := range p.Options {
			switch v := value.(type) {
			case string:
				builder.WriteString(fmt.Sprintf(", %s:%s", key, v))
			case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
				builder.WriteString(fmt.Sprintf(", %s:%v", key, v))
			}
		}

		// 添加 case 分支
		for _, c := range p.Cases {
			builder.WriteString(", " + c.String())
		}
	}

	builder.WriteString("}")
	return builder.String()
}

// Case 表示函数调用中的一个情况或选项
//
// 语法规则: 选择器 {值}
//
// 示例:
//   - one {1 条消息}
//   - =0 {没有消息}
//   - other {# 条消息}
//   - male {他}
//
// 使用细节:
// - 选择器: 匹配条件，如 "one", "=0", "other"
// - 值: 匹配时要输出的内容，可以是任意节点类型
// - 显式匹配: 表示是否是精确匹配（如 =0 是显式的，而 one 是预定义的）
// - 用于 plural/select/selectordinal 等需要分支选择的函数
//
// 设计模式: 组合模式中的叶子节点(Leaf)
type Case struct {
	// Selector 是匹配条件
	// - 对于 plural 类型: 可以是 "zero", "one", "two", "few", "many", "other" 或 "=0", "=1" 等
	// - 对于 select 类型: 任意的字符串标识符
	// - 大小写敏感
	//
	// 示例 (输入 => 解析结果):
	//   - "one" => Selector: "one" (复数形式，表示单数)
	//   - "=0" => Selector: "=0" (精确匹配0)
	//   - "male" => Selector: "male" (性别选择)
	//   - "other" => Selector: "other" (默认情况)
	//   - "few" => Selector: "few" (某些语言中表示少量)
	//   - "many" => Selector: "many" (某些语言中表示多数)
	//   - "=42" => Selector: "=42" (精确匹配42)
	Selector string

	// Value 是匹配时要输出的内容
	// - 可以是任何 Node 类型
	// - 通常是 Text 或包含其他节点的复合结构
	//
	// 示例 (输入 => 解析结果):
	//   - "1 条消息" => Value: &Text{Value: "1 条消息"}
	//   - "{count} 条消息" => Value: 包含 Placeholder 的复合节点
	//   - "{gender, select, male {他的} other {他们的}} 消息" => Value: 包含嵌套 select 的复合节点
	//   - "" => Value: &Text{Value: ""} (空字符串是有效值)
	Value Node

	// Explicit 表示是否是显式匹配
	// - true: 使用 = 前缀的精确匹配 (如 =0, =1)
	// - false: 使用预定义的类别 (如 one, other)
	// 影响匹配优先级和回退行为
	//
	// 示例 (输入 => 解析结果):
	//   - "=0" => Explicit: true (显式匹配)
	//   - "one" => Explicit: false (预定义类别)
	//   - "other" => Explicit: false (特殊预定义类别)
	//   - "=1" => Explicit: true (显式匹配)
	//   - "few" => Explicit: false (预定义复数类别)
	Explicit bool
}

func (c *Case) node() {}

// String 返回 case 的字符串表示
func (c *Case) String() string {
	return fmt.Sprintf("%s {%v}", c.Selector, c.Value)
}
