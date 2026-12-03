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

	fmt.Printf("Hasil luas dan lingkaran dari jari-jari %d:\nLuas = %.2f\nKeliling = %.2f", r, luas, keliling)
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