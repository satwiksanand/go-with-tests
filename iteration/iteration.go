package iteration_test

import "strings"

const repeatCount = 10

func Repeat(char string) string {
	res := ""
	for i := 0; i < repeatCount; i++ {
		res += char
	}
	return res
}

func RepeatStringBuilder(char string) string {
	var res strings.Builder
	for i := 0; i < repeatCount; i++ {
		res.WriteString(char)
	}
	return res.String()
}
