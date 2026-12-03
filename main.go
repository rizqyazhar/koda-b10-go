package main

import "fmt"

func main() {
	const phi float32 = 3.14

	var r uint = 10

	fmt.Println(luas(phi, r))

	fmt.Println(keliling(phi, r))

	luas, keliling := hitungLingkaran(phi, r)

	fmt.Printf("Hasil luas dan lingkaran dari jari-jari %d:\nLuas = %.2f\nKeliling = %.2f", r, luas, keliling)
}

func luas(phi float32, r uint) (hasil float32) {
	hasil = phi * float32(r) * float32(r)
	return hasil
}

func keliling(phi float32, r uint) (hasil float32) {
	hasil = 2 * phi * float32(r)
	return hasil
}

func hitungLingkaran(phi float32, r uint) (luas, keliling float32) {
	luas = phi * float32(r) * float32(r)
	keliling = 2 * phi * float32(r)
	return luas, keliling
}