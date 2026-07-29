package chance

import(
    "math/rand"
)

// RollADie returns a random int d with 1 <= d <= 20.
func RollADie() int {
	d := 1 + rand.Intn(20)
    return d
}

// GenerateWandEnergy returns a random float64 f with 0.0 <= f < 12.0.
func GenerateWandEnergy() float64 {
	
    var b float64 = 12.0

    f := b * rand.Float64()
	return f
}

// ShuffleAnimals returns a slice with all eight animal strings in random order.
func ShuffleAnimals() []string {
	s := []string{
        "ant",
        "beaver",
        "cat",
        "dog",
        "elephant",
        "fox",
        "giraffe",
        "hedgehog",
    }

    rand.Shuffle(len(s), func(i int, j int){
        s[i], s[j] = s[j], s[i]
    })
    return s
}
