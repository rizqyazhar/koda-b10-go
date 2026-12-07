package minitask3

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Minitask3Menu() {
	scores := []int{50, 75, 66, 20, 32, 90}
	
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("\nHere is your slice\n%v\nEnter the number you want to insert (e.g insert 88)\n>> ", scores)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		}

		inp := strings.TrimSpace(scanner.Text())

		n, err := strconv.ParseUint(inp, 10, 64)
		
		if err != nil {
			fmt.Println("Input must be a positive integer")
		}

		saved := []int{}
		for i, score := range scores {
			if score == 66 {
				left := scores[:i+1]
				right := scores[i+1:]
				saved = append(saved, left...)
				saved = append(saved, int(n))
				saved = append(saved, right...)
				break
			} else {
				continue
			}
		}

		for _,out := range saved {
			fmt.Println(out)
		}

		for {
			fmt.Print("\nAnything else?\n0: Back to Home\n>> ")
			scanner.Scan()
			inp2 := strings.TrimSpace(scanner.Text())
			switch inp2 {
			case "0":
				return
			default:
				fmt.Println("We don't have that option")
			}
		}
	}
}