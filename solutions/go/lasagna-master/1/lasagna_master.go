package lasagna

func PreparationTime(layers []string, prepTime int) int {
	if prepTime <= 0 {
		prepTime = 2
	}
	return prepTime * len(layers)
}

func Quantities(layers []string) (noodles int, sauce float64) {
	for _, layer := range layers {
		if layer == "sauce" {
			sauce += 0.2
		}
		if layer == "noodles" {
			noodles += 50
		}
	}
	return
}

func AddSecretIngredient(friendsList []string, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(amounts []float64, portions int) []float64 {
	var scaledAmounts = []float64{}
	for _, amount := range amounts {
		scaledAmounts = append(scaledAmounts, amount*float64(portions)/2)
	}
	return scaledAmounts
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
