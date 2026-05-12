package main

import (
	"fmt"
	validateuserinput "goBookingApp/inputValidation"
	"sync"
	"time"
)

const confName = "Go Conference"

var confTickets uint = 50
var remainTickets uint = confTickets

type UserData struct {
	userName      string
	userEmail     string
	ticketsBought uint
}

var booking = make([]UserData, 0)

var wg = sync.WaitGroup{}

func main() {

	for i := 0; remainTickets > 0 && len(booking) < 50; i++ {
		var userTickets uint = 0

		fmt.Printf("\n\nWelcome to %v\nBuy Your Tickets Here\nTotal Tickets: %v\nRemaining Tickets: %v\n",
			confName, confTickets, remainTickets)

		fmt.Println("Please enter your name")
		//Call function to get user's name
		userName := validateuserinput.GetUserName()

		fmt.Println("Please enter your email address")
		//Call function to get user's email
		userEmail := validateuserinput.GetUserEmail()

		fmt.Printf("\n\n\nWelcome %v How many tickets do you want to buy?\n", userName)
		//Call function to get user's number of tickets
		remainTickets, userTickets = validateuserinput.GetUserTickets(remainTickets)

		//Append user data to booking list
		var userData = UserData{

			userName:      userName,
			userEmail:     userEmail,
			ticketsBought: userTickets,
		}
		booking = append(booking, userData)

		//Call function to send ticket to user's email
		wg.Add(1)
		go sendTicket(userName, userEmail, userTickets)
	}
	fmt.Printf("\n%v ", booking)
	wg.Wait()

}
func sendTicket(userName string, userEmail string, userTickets uint) {
	//Simulate sending ticket by sleeping for 3 seconds
	time.Sleep(3 * time.Second)
	var ticket = fmt.Sprintf("Hello %v you have successfully bought %v ticket(s) to %v\n", userName, userTickets, confName)
	fmt.Printf("Sending ticket:\n%v\nto email address %v\n", ticket, userEmail)
	wg.Done()
}
