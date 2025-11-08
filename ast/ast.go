package ast

// Parse 解析ICU消息字符串
// 这是一个公共入口点，方便其他包使用解析功能
func Parse(input string) (*Message, error) {
	parser := NewParser(input)
	return parser.Parse()
}
