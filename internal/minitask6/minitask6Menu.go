package minitask6

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func Minitask6Menu(scanner *bufio.Scanner) {
	filePath := "./internal/minitask6/file1.txt"

	defer func() {
		if err := recover(); err != nil {
			fmt.Println("\nRECOVER:", err)
		}
	}()

	o, err := os.Open(filePath)
	
	if err != nil {
		fmt.Println("Error: ", err)
	}

	defer o.Close()

	f,err := io.ReadAll(o)

	if err != nil {
		panic("Can't read the file")
	}
	
	fmt.Println("\nIsi file: ", string(f))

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