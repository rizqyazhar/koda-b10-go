package minitask4

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Minitask4Menu() {
	fmt.Println("\nPersonal Information")
	fmt.Println("======================")
	p1 := Person{
		name:      "Budi",
		photo:     "https://pexels.com/profile.jpg",
		email:     "budi@mail.com",
		age:       50,
		tel:       "081321982379",
		isMarried: false,
		education: Education{
			name:  "S1",
			major: "Teknik Informatika",
		},
	}
	
	fmt.Printf("Nama: %s\nFoto: %s\nEmail: %s\nUmur: %d\nNomor Telepon: %s\nStatus Pernikahan: %t\nRiwayat pendidikan: %s, Jurusan %s", p1.name, p1.photo, p1.email, p1.age, p1.tel, p1.isMarried, p1.education.name, p1.education.major)
	fmt.Println("\n======================")

	scanner := bufio.NewScanner(os.Stdin)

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