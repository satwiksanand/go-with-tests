package iteration_test

const repeatCount = 5

func Repeat(char string) string {
	res := ""
	for i := 0; i < repeatCount; i++ {
		res += char
	}
	return res
}
