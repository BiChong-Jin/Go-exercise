package techpalace
import (
    "strings"
	"fmt"
)

// WelcomeMessage returns a welcome message for the customer.
func WelcomeMessage(customer string) string {
	//panic("Please implement the WelcomeMessage() function")
	return "Welcome to the Tech Palace, " + strings.ToUpper(customer)
}

// AddBorder adds a border to a welcome message.
func AddBorder(welcomeMsg string, numStarsPerLine int) string {
	//panic("Please implement the AddBorder() function")
	starsOneLine := strings.Repeat("*", numStarsPerLine)
    
    return starsOneLine + "\n" + welcomeMsg + "\n" + starsOneLine
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
	//panic("Please implement the CleanupMessage() function")
	lineContainMsg := strings.Split(oldMsg, "\n")[1]
	
 //    fmt.Println("lineContainMsg")
 //    fmt.Println(lineContainMsg)
	// fmt.Println(" ")

    var newRawMsg string
    
	if strings.Contains(lineContainMsg, "*") {
        newRawMsg = strings.Split(lineContainMsg, "*")[1]
    } else {
        newRawMsg = lineContainMsg
    }
    

	// fmt.Println("newRawMsg")
 //    fmt.Println(newRawMsg)
 //    fmt.Println(" ")
    
    newMsg := strings.TrimSpace(newRawMsg)
	
    fmt.Println("newMsg")
    fmt.Println(newMsg)
    
    return newMsg
}
