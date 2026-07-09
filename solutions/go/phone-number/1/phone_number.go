package phonenumber
import (
    u "unicode"
    s "strings"
    e "errors"
)

func Number(phoneNumber string) (string, error) {
	numberNumerical := s.Map(func (r rune) rune {
        if u.IsDigit(r) {
            return r
        }

        return -1
    }, phoneNumber)

    numLength := len(numberNumerical)

	if (numLength) != 10 && numLength != 11 {
        return "", e.New("invalid phone number, invalid length")
    }
    
    if numLength == 11 {
    	if string(numberNumerical[0]) != "1" {
            return "", e.New("invalid phone number, starting num is not 1")
        } else {
            numberNumerical = numberNumerical[1:]
        }
    }

    if int(numberNumerical[0] - '0') < 2 {
        return "", e.New("invalid area code, start with num less than 2")
    }

    if int(numberNumerical[3] - '0') < 2 {
        return "", e.New("invalid mid num, start with num less than 2")
    }

    return numberNumerical, nil
}

func AreaCode(phoneNumber string) (string, error) {
	numberNumerical, err := Number(phoneNumber)
	if err != nil {
        return "", err
    }

    return numberNumerical[:3], nil
}

func Format(phoneNumber string) (string, error) {
	numberNumerical, err := Number(phoneNumber)
    if err != nil {
        return "", err
    }

    areaCode := numberNumerical[:3]
    midNum := numberNumerical[3 : 6]
    lastNum := numberNumerical[6:]

    words := []string{"(", areaCode, ")", " ", midNum, "-", lastNum}

    return s.Join(words, ""), nil
}
