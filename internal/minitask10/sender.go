package minitask10

func Sender(cMsg chan<- SMsg) {
	defer close(cMsg)

	messages := []SMsg{
		{SenderName: "John", MsgContent: "Floor sweeping"},
		{SenderName: "Josh", MsgContent: "Clothes washing"},
		{SenderName: "Alena", MsgContent: "Dishes washing"},
		{SenderName: "Mary", MsgContent: "Cooking"},
		{SenderName: "Will", MsgContent: "Grocery shoping"},
	}

	for _, message := range messages {
		cMsg <- message
	}
}

type SMsg struct {
	SenderName string
	MsgContent string
}
