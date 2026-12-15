package binarysearch

func SearchInts(list []int, key int) int {
	start, end := 0, len(list)

	for start < end {
		mid := start + (end-start)/2

		if list[mid] == key {
			return mid
		}
		if list[mid] > key {
			end = mid
		} else {
			start = mid + 1
		}
	}

	return -1
}
