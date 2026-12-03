package main

import (
	"fmt"
	"math"
)

func main() {
	var r uint = 10

	fmt.Println(luas(r))

	fmt.Println(keliling(r))

	luas, keliling := hitungLingkaran(r)

	fmt.Printf("Hasil luas dan lingkaran dari jari-jari %d:\nLuas = %.2f\nKeliling = %.2f\n", r, luas, keliling)

	tr(2)
}

func tr(inp int) {
	if inp > 3{
		for i:= 0; i<inp; i++ {
			out := ""
			for j:=inp; j>i; j-- {
				out += "*"
			} 
			fmt.Println(out)
		}
	} else {
		fmt.Println("Input salah...\nMinimal input 3")
	}
}

func luas(r uint) (hasil float32) {
	hasil = math.Phi * float32(r) * float32(r)
	return hasil
}

func keliling(r uint) (hasil float32) {
	hasil = math.Phi * float32(r)
	return hasil
}

func hitungLingkaran(r uint) (hluas, hkeliling float32) {
	hluas = luas(r);
	hkeliling = keliling(r)
	return hluas, hkeliling
}