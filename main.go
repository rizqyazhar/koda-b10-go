package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/rizqyazhar/koda-b10-go/internal/minitask1"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask10"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask2"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask3"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask4"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask5"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask6"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask7"
	"github.com/rizqyazhar/koda-b10-go/internal/minitask9"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nHi, Welcome! What are you looking for?\n1: Minitask 1\n2: Minitask 2\n3: Minitask 3\n4: Minitask 4\n5: Minitask 5\n6: Minitask 6\n7: Minitask 7\n9: Minitask 9\n10: Minitask 10\n0: Exit\n>> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error:", err)
			}
			return
		} 
		inp := strings.TrimSpace(scanner.Text())
		switch inp {
		case "0":
			fmt.Println("Thank you, have a nice day!")
			return
		case "1":
			minitask1.Minitask1Menu()
		case "2":
			minitask2.Minitask2Menu()
		case "3":
			minitask3.Minitask3Menu()
		case "4":
			minitask4.Minitask4Menu()
		case "5":
			minitask5.Minitask5Menu()
		case "6":
			minitask6.Minitask6Menu(scanner)	
		case "7":
			minitask7.Minitask7Menu(scanner)
		case "9":
			minitask9.Minitask9Menu(scanner)
		case "10":
			minitask10.Minitask10Menu(scanner)
		default:
			fmt.Println("We don't have that option")
		}
	}
}



