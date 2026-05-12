package main

import (
	"fmt"
	validateuserinput "goBookingApp/inputValidation"
)

const confName = "Go Conference"

var confTickets uint = 50
var remainTickets uint = confTickets
var bookings = []string{}

func main() {

	for remainTickets > 0 {

		fmt.Printf("\n\nWelcome to %v\nBuy Your Tickets Here\nTotal Tickets: %v\nRemaining Tickets: %v\n",
			confName, confTickets, remainTickets)

		fmt.Println("Please enter your name")
		//Call function to get user's name
		userName := validateuserinput.GetUserName()

		fmt.Println("Please enter your email address")
		//Call function to get user's email
		validateuserinput.GetUserEmail()

		fmt.Printf("\n\n\nWelcome %v How many tickets do you want to buy?\n", userName)
		//Call function to get user's number of tickets
		remainTickets = validateuserinput.GetUserTickets(remainTickets, bookings)

	}
}
