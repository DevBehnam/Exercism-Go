package lasagnamaster

// TODO: define the 'PreparationTime()' function
func PreparationTime(layers []string, minutePerLayer int) (total int) {
	total = len(layers)
	if minutePerLayer == 0 {
		total *= 2
	} else {
		total *= minutePerLayer
	}
	return total
}

// TODO: define the 'Quantities()' function
func Quantities(layers []string) (noodles int, sauce float64) {
	for _, layer := range layers {
		switch layer {
		case "noodles":
			noodles += 50
		case "sauce":
			sauce += 0.2
		}
	}
	return
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(newIngredient []string, ingredients []string) {
	ingredients[len(ingredients)-1] = newIngredient[len(newIngredient)-1]
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(forTwoAmounts []float64, people int) (amount []float64) {
	amount = make([]float64, len(forTwoAmounts))
	for i, twoAmount := range forTwoAmounts {
		amount[i] = twoAmount * float64(people) / 2
	}
	return
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
