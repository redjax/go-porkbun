package notify

type None struct{}

func NewNone() *None {
	return &None{}
}

func (n *None) Send(Message) error {
	return nil
}
