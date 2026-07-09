package darts
import (
    m "math"
)

func Score(x, y float64) int {
	distance := distance64(x, y)

    if (distance <= 1) {
        return 10
    } else if (distance > 1 && distance <= 5 ) {
        return 5
    } else if (distance > 5 && distance <= 10) {
        return 1
    } else {
        return 0
    }
}

func distance64(x, y float64) float64 {
    return m.Sqrt(x * x + y * y)
}
