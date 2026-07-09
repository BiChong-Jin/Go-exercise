package luhn
import (
    s "strings"
    r "regexp"
)

func Valid(id string) bool {    
	processedId := s.ReplaceAll(id, " ", "")

    reg := r.MustCompile(`\D`)

	if (reg.MatchString(processedId)) {
        return false
    }
    
    if (processedId == "0") {
        return false
    }

    byteSliceId := []byte(processedId)
    
    result := 0
	reversedIdx := 1
    
    for i := len(byteSliceId) - 1; i >= 0; i-- {
        
        if (reversedIdx % 2 != 0) {
            result += convertByteToDigit(byteSliceId[i])
        } else {
            currChar := byteSliceId[i]
            currDigit := convertByteToDigit(currChar)
    		currDigitDouble := currDigit * 2
    
            if (currDigitDouble) > 9 {
    			currDigitDouble = currDigitDouble - 9
            }
            result += currDigitDouble
        }

        reversedIdx += 1
    }
    
    if (result % 10 == 0) {
        return true
    }

    return false
}

func convertByteToDigit(b byte) int {
    return int(b - '0')
}