package minitask9

import (
	"fmt"
	"time"
)

func ClothesWashing() {
	fmt.Println("Clothes washing start")
	time.Sleep(time.Millisecond * 500)
	fmt.Println("Clothes washing end")
}

func Showering() {
	fmt.Println("Showering start")
	time.Sleep(time.Millisecond * 300)
	fmt.Println("Showering end")
}

func BreakFast() {
	fmt.Println("Breakfast start")
	time.Sleep(time.Millisecond * 100)
	fmt.Println("Breakfast end")
}