package minitask7

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phone string) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p *Person) ShowPerson() {
	fmt.Printf("\nName: %s\nAlamat: %s\nPhone: %s", p.Name, p.Address, p.Phone)
}

func (p *Person) GreetPerson(name string) {
	fmt.Printf("\nHi, %s", name)
}

func (p *Person) UpdatePerson(newName string) {
	p.Name = newName
}