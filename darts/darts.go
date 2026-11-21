package darts

func Score(x, y float64) int {
	distance2 := x*x + y*y
	if distance2 > 100 {
		return 0
	} else if distance2 <= 1 {
		return 10
	} else if distance2 <= 25 {
		return 5
	} else {
		return 1
	}
}
