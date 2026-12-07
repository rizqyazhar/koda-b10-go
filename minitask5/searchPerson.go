package minitask5

import "strings"

func SearchPerson(users []string, name string) []string {
	out := []string{}

	for _, user := range users {
		lowered := strings.ToLower(user)
		if lowered == name {
			out = append(out, user)
		}
	}
	return out
}