package lasagnamaster

// TODO: define the 'PreparationTime()' function
func PreparationTime(layers []string, time int) int {
	if time == 0 {
        return len(layers) * 2
    }

    return len(layers) * time
}

// TODO: define the 'Quantities()' function
func Quantities(layers []string) (noodles int, sauce float64){
	noodles = 0
    sauce = 0.0

    for i := 0; i < len(layers); i++ {
        if (layers[i] == "sauce") {
            sauce = sauce + 0.2
        }

        if (layers[i] == "noodles") {
            noodles = noodles + 50
        }
    }

    return noodles, sauce
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendsList, myList []string) {
    lengthMy := len(myList)
    lengthFriend := len(friendsList)
    myList[lengthMy - 1] = friendsList[lengthFriend - 1]
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(amounts []float64, portions int) []float64 {
    num := float64(portions) / 2
    res := make([]float64, len(amounts))
    copy(res, amounts)
    
    for i, amount := range res {
        amount = amount * float64(num)
    	res[i] = amount
    }

    return res
}
// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
