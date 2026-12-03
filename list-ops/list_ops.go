package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	result := initial

	for _, num := range s {
		result = fn(result, num)
	}

	return result
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	result := initial

	for i := len(s) - 1; i >= 0; i-- {
		result = fn(s[i], result)
	}

	return result
}

func (s IntList) Filter(fn func(int) bool) IntList {
	result := make(IntList, 0, len(s))

	for _, num := range s {
		if fn(num) {
			result = append(result, num)
		}
	}

	return result
}

func (s IntList) Length() int {
	l := 0

	for range s {
		l++
	}

	return l
}

func (s IntList) Map(fn func(int) int) IntList {
	result := make(IntList, 0, len(s))

	for _, num := range s {
		result = append(result, fn(num))
	}

	return result
}

func (s IntList) Reverse() IntList {
	l := len(s)
	result := make(IntList, 0, l)

	for i := l - 1; i >= 0; i-- {
		result = append(result, s[i])
	}

	return result
}

func (s IntList) Append(lst IntList) IntList {
	result := make(IntList, 0, len(s)+len(lst))

	for _, num := range s {
		result = append(result, num)
	}
	for _, num := range lst {
		result = append(result, num)
	}

	return result
}

func (s IntList) Concat(lists []IntList) IntList {
	lenSum := len(s)
	for _, list := range lists {
		lenSum += len(list)
	}

	result := make(IntList, 0, lenSum)

	for _, list := range lists {
		for _, num := range list {
			result = append(result, num)
		}
	}

	return result
}
