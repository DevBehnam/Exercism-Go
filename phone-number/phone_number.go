package phonenumber

import (
	"fmt"
	"strconv"
	"strings"
)

func Number(phoneNumber string) (res string, err error) {
	phoneNumber = strings.TrimPrefix(strings.TrimPrefix(phoneNumber, "+"), "1")
	builder := strings.Builder{}
	for i := 0; i < len(phoneNumber); i++ {
		r := phoneNumber[i]
		if r == ' ' || r == '-' || r == '.' || r == '(' || r == ')' {
			continue
		} else if _, err := strconv.Atoi(string(r)); err != nil {
			return "", err
		}
		builder.WriteByte(r)
	}
	res = builder.String()
	if len(res) != 10 {
		err = fmt.Errorf("invalid phone number %s", phoneNumber)
	}
	if n, _ := strconv.Atoi(string(res[0])); n < 2 || n > 9 {
		err = fmt.Errorf("invalid phone number %s", phoneNumber)
	}
	if n, _ := strconv.Atoi(string(res[3])); n < 2 || n > 9 {
		err = fmt.Errorf("invalid phone number %s", phoneNumber)
	}

	return res, err
}

func AreaCode(phoneNumber string) (string, error) {
	res, err := Number(phoneNumber)
	if err == nil {
		res = res[0:3]
	}
	return res, err
}

func Format(phoneNumber string) (string, error) {
	res, err := Number(phoneNumber)
	if err != nil {
		return res, err
	}
	return fmt.Sprintf("(%s) %s-%s", res[0:3], res[3:6], res[6:]), nil
}
