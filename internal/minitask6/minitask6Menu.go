package minitask6

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func Minitask6Menu(scanner *bufio.Scanner) {
	filePaths := []string{
		"./internal/minitask6/file1.txt",
		"./internal/minitask6/file.txt",
		"./internal/minitask6/",
	}

	defer func() {
		if err := recover(); err != nil {
			fmt.Println("\nRECOVER:", err)
		}
	}()

	for _,filePath := range filePaths {
		AccessFile(filePath)
	}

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

func AccessFile(filePath string) {
	o, err := os.Open(filePath)
	
	if err != nil {
		fmt.Println("\nError: ", err)
	}

	defer o.Close()

	f,err := io.ReadAll(o)

	if err != nil {
		panic("Can't read the file")
	}
	
	fmt.Println("\nIsi file: ", string(f))
}