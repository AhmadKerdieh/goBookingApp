package main

import (
	"fmt"
)

func main() {

	const confName = "Go Conference"
	var confTickets uint = 50
	var remainTickets uint = confTickets
	var bookings [50]string

	fmt.Printf("Welcome to %v\nBuy Your Tickets Here\nTotal Tickets: %v\nRemaining Tickets: %v", confName, confTickets, remainTickets)

	var userName string
	var userTickets uint
	var userEmail string

	fmt.Println("\n\n\n Hello, Please enter your name:")

	fmt.Scan(&userName)

	bookings[0] = userName

	fmt.Println("Please enter your email address")
	fmt.Scan(&userEmail)

	fmt.Printf("\n\n\n Welcome %v How many tickets do you want to buy?\n", userName)

	fmt.Scan(&userTickets)

	if userTickets > remainTickets {
		fmt.Printf("We only have %v tickets remaining, so you can't buy %v tickets\n", remainTickets, userTickets)
	} else {
		fmt.Printf("Thank you %v for buying %v tickets. You will receive a confirmation email at %v shortly\n", userName, userTickets, userEmail)
		remainTickets = remainTickets - userTickets

	}
}
