package minitask2

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Minitask2Menu() {
	scanner := bufio.NewScanner(os.Stdin)

	outer:
	for {
		fmt.Print("\nEnter the height of upside-down right triangle (minimum height: 3)\n>> ")
		if (!scanner.Scan()) {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error", err)
			}
			return
		}
		inp := strings.TrimSpace(scanner.Text())
		n, err := strconv.ParseUint(inp, 10, 8)

		if err != nil {
			fmt.Println("Input must be a positive integer")
		}

		if n < 3 {
		fmt.Println("Input salah...\nMinimal input 3")
			continue outer
		}

		GenTr(int(n))

		for {
			fmt.Print("\nAnything else?\n1: Recreate\n0: Back to Home\n>> ")
			scanner.Scan()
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
