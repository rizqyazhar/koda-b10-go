package minitask4

type Person struct {
	name      string
	photo     string
	email     string
	age       uint
	tel       string
	isMarried bool
	education Education
}

type Education struct {
	name  string
	major string
}