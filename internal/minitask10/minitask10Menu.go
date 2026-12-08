package minitask10

import (
	"bufio"
	"fmt"
	"strings"
)

func Minitask10Menu(scanner *bufio.Scanner) {
	fmt.Println("\nWhiteboard:")
	receiver()
	fmt.Println("")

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