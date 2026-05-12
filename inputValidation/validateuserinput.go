package validateuserinput

import (
	"fmt"
	"strings"
)

var userName string
var userTickets uint
var userEmail string

func GetUserName() string {
	//Accept only valid names with at least 2 characters
	for isValidName := false; isValidName == false; {
		fmt.Scan(&userName)
		isValidName = len(userName) >= 2
		if !isValidName {
			fmt.Printf("Invalid name, please enter a valid name with at least 2 characters\n")
		}
	}
	return userName
}
func GetUserEmail() string {
	//Accept only valid email addresses with at least 5 characters and containing "@"
	for isValidEmail := false; isValidEmail == false; {
		fmt.Scan(&userEmail)
		isValidEmail = len(userEmail) >= 5 && strings.Contains(userEmail, "@")
		if !isValidEmail {
			fmt.Printf("Invalid email, please enter a valid email address\n")
		}
	}
	return userEmail
}
func GetUserTickets(remainTickets uint, bookings []string) uint {
	//Accept only valid ticket numbers that are greater than 0 and less than or equal to the remaining tickets
	for isValidUserTickets := false; isValidUserTickets == false; {
		fmt.Scan(&userTickets)
		isValidUserTickets = userTickets > 0 && userTickets <= remainTickets
		if !isValidUserTickets {
			fmt.Printf("Invalid ticket number.We only have %v tickets remaining,", remainTickets)
		} else {
			fmt.Printf("\nThank you %v for buying %v tickets. You will receive a confirmation email at %v shortly\n", userName, userTickets, userEmail)
			bookings = append(bookings, userName)
			remainTickets = remainTickets - userTickets
		}
	}
	return remainTickets
}
