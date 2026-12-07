package minitask1

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Minitask1Menu() {
	scanner := bufio.NewScanner(os.Stdin)
outer:
	for {
		fmt.Print("\nEnter the radius of the circle to calculate its area and circumference\n>> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		}
		inp := strings.TrimSpace(scanner.Text())
		rad, err := strconv.ParseUint(inp, 10, 64)
		if err != nil {
			fmt.Println("Input must be a positive integer!")
			continue
		}
		area, circumference := CalcCircle(float32(rad))
		fmt.Printf("Results:\nArea of circle: %.2f\nCircumference of circle: %.2f\n", area, circumference)
		for {
			fmt.Print("\nAnything else?\n1: Recalculate\n0: Back to Home\n>> ")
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