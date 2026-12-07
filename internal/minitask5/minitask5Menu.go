package minitask5

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Minitask5Menu() {
	users := []string{
		"John", "Josh", "Willian", "Angela", "Arthur", "Yuna",
	}

	scanner := bufio.NewScanner(os.Stdin)
	outer:
	for {
		fmt.Print("\nEnter a name to search\n>> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error: ", err)
			}
			return
		}
		inp := strings.ToLower(strings.TrimSpace(scanner.Text()))

		saved := SearchPerson(users, inp)

		fmt.Print("\nHere's your slice:\n", saved)

		for {
		fmt.Print("\n\nAnything else?\n1: Search again\n0: Back to Home\n>> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		}
			inp2 := strings.TrimSpace(scanner.Text())
			switch inp2 {
			case "1":
				continue outer
			case "0":
				return
			default:
				fmt.Println("We don't have that option")
			}
		}
	}
}