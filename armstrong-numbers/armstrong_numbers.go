package armstrongnumbers

func IsNumber(n int) bool {
	sum := 0
	digits := getDigits(n)
	for _, digit := range digits {
		sum += power(digit, len(digits))
	}
	return sum == n
}

func getDigits(num int) (digits []int) {
	if num == 0 {
		digits = append(digits, 0)
	}
	for num > 0 {
		digits = append(digits, num%10)
		num /= 10
	}
	return
}

func power(num, power int) int {
	result := num
	for range power - 1 {
		result *= num
	}
	return result
}
