package notify

type Message struct {
	Title    string
	Message  string
	Priority int
}

type Notifier interface {
	Send(Message) error
}
