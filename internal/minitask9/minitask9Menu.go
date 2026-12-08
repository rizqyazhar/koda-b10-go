package minitask9

import (
	"bufio"
	"fmt"
	"strings"
	"sync"
)

func Minitask9Menu(scanner *bufio.Scanner) {
	fmt.Println("Daily Activity:")
	fmt.Println("------------------------------")

	acts := []func(){
		BreakFast, ClothesWashing, Showering,
	}

	var wg sync.WaitGroup

	for _,act := range acts {
		wg.Go(act)
	}

	wg.Wait()
	fmt.Println("Berangkat Kerja")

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