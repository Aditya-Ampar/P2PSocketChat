package chat

import "sync"

type FlowController struct {
	mu          sync.Mutex
	maxInFlight int
	inFlight    int
}

func NewFlowController(max int) *FlowController {
	return &FlowController{
		maxInFlight: max,
	}
}

func (f *FlowController) CanSend() bool {

	return f.inFlight < f.maxInFlight
}

func (f *FlowController) OnSend() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.inFlight < f.maxInFlight {
		f.inFlight++
		return true
	}
	return false
}

func (f *FlowController) OnAck() {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.inFlight > 0 {
		f.inFlight--
	}
}
