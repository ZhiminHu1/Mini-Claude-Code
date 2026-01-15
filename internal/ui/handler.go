package ui

type StreamOutput struct {
	eventChan <-chan OutputEvent
	done      chan struct{}
	formatter *Formatter
}

func NewStreamOutput(eventChan <-chan OutputEvent) *StreamOutput {
	return &StreamOutput{
		eventChan: eventChan,
		done:      make(chan struct{}),
		formatter: NewFormatter(),
	}
}

func (h *StreamOutput) Handle(event OutputEvent) {
	switch event.Type {
	case OutputTypeReasoning:
		h.formatter.PrintReasoning(event.Data)
	case OutputTypeContent:
		h.formatter.PrintContent(event.Data)
	default:
		return
	}
}
func (h *StreamOutput) Close() {
	close(h.done)
}
func (h *StreamOutput) Start() {
	go func() {
		defer close(h.done)
		for event := range h.eventChan {
			h.Handle(event)
		}
	}()
}

func (h *StreamOutput) Wait() {
	<-h.done
}
