package minitask10

import "fmt"

func receiver() {
	cMsg := make(chan SMsg)

	go func() {
		Sender(cMsg)
	}()

	for data := range cMsg {
		fmt.Printf("\nPesan: %s\nPengirim: %s\n-------------------", data.MsgContent,data.SenderName)
	}
}