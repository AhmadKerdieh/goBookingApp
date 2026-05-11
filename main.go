package main

import (
	"fmt"
)

func main() {

	const confName = "Go Conference"
	confTickets := 50
	remainTickets := 50

	fmt.Printf("Welcome to %v\nBuy Your Tickets Here\nTotal Tickets: %v\nRemaining Tickets: %v", confName, confTickets, remainTickets)

	var userName string
	var userTickets uint

	fmt.Println("\n\n\n Hello, Please enter your name:")

	fmt.Scan(&userName)

	fmt.Printf("\n\n\n Welcome %v How many tickets do you want to buy?\n", userName)

	fmt.Scan(&userTickets)

}
