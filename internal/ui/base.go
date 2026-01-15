package ui

type OutputType string

// 输出类型
const (
	OutputTypeReasoning OutputType = "reasoning_content" // 思考过程
	OutputTypeContent   OutputType = "content"           // 正常内容
)

// OutputEvent 输出事件
type OutputEvent struct {
	Type OutputType
	Data string
}
type OutputHandler interface {
	Handle(event OutputEvent)
	Close()
}
