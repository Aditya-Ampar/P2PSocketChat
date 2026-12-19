package chat

type FlowController struct {
	maxInFlight			int
	inFlight				int
}

func NewFlowController(max int) *FlowController {
	return &FlowController{
		maxInFlight: max
	}
}

func (f *FlowController) CanSend() bool {
	return f.inFlight < f.maxInFlight
}

func (f *FlowController) OnSend() {
	if f.CanSend() {
		f.inFlight++
	}
}

func (f *FlowController) OnAck() {
	if f.inFlight > 0 {
		f.inFlight--
	}
}
