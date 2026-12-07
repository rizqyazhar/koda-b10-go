package minitask2

import (
	"fmt"
	"strings"
)

func GenTr(inp int) {
	fmt.Println("")
	for i := 0; i < inp; i++ {
		var out strings.Builder
		for j := inp; j > i; j-- {
			out.WriteString("*")
		}
		fmt.Println(out.String())
	}
}