package collatzconjecture
import (
    e "errors"
)

func CollatzConjecture(n int) (int, error) {
	if n <= 0 {
        return -1, e.New("invalid number.")
    }
    
    steps := 0
    
    for (n != 1) {
        if (n % 2 == 0) {
            n = n / 2

        } else {
            n = n * 3 + 1
        }   
        steps += 1
    }

    return steps, nil
}

