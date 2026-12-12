package sublist

func Sublist(l1, l2 []int) Relation {
	var relation Relation = RelationUnequal

	switch {
	case equals(l1, l2):
		relation = RelationEqual
	case contains(l1, l2):
		relation = RelationSuperlist
	case contains(l2, l1):
		relation = RelationSublist
	}

	return relation
}

// equals returns if the two given slices are equals
func equals(l1, l2 []int) bool {
	if len(l1) != len(l2) {
		return false
	}

	equals := true

	for i := range l1 {
		if l1[i] != l2[i] {
			equals = false
			break
		}
	}
	return equals
}

// contains determines if l1 contains l2 (l1 is as superlist of l2)
func contains(l1, l2 []int) bool {
	if len(l1) < len(l2) {
		return false
	}
	if len(l2) == 0 {
		return true
	}

	contains := false

	for i := 0; i+len(l2) <= len(l1); i++ {
		if equals(l2, l1[i:i+len(l2)]) {
			contains = true
			break
		}
	}

	return contains
}
