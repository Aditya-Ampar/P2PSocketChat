package chat

type Chat struct {
	transport		Transport
	queue				*MessageQueue
	tracker			*AckTracker
	flow				*FlowController
}

func New(t Transport) *Chat	{
	return &Chat{
		transport:	t,
		queue:			NewMessageQueue(100),
		tracker:		NewAckTracker(),
		flow:				NewFlowController(5),
	}
}
