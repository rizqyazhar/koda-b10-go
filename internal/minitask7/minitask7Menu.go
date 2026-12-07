package minitask7

import (
	"bufio"
	"fmt"
	"strings"
)

func Minitask7Menu(scanner *bufio.Scanner) {
	person1 := NewPerson("John", "Jakarta", "081512345678")

	person1.ShowPerson()
	person1.GreetPerson(person1.Name)
	person1.UpdatePerson("Josh")
	person1.GreetPerson(person1.Name)

	for {
		fmt.Print("\nAnything else?\n0: Back to Home\n>> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		}
			inp2 := strings.TrimSpace(scanner.Text())
			switch inp2 {
			case "0":
				return
			default:
				fmt.Println("We don't have that option")
			}
		}
}