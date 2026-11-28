package reversestring

// import "strings"
import "slices"

func Reverse(input string) string {
	runes := []rune(input)
	slices.Reverse(runes)
	return string(runes)
}

// func Reverse(input string) string {
// 	sb := strings.Builder{}
// 	runes := []rune(input)
// 	for i := len(runes); i > 0; i-- {
// 		sb.WriteRune(runes[i-1])
// 	}
// 	return sb.String()
// }
