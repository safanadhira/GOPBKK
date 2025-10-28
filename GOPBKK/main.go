package main

import (
	"fmt"
	"booking-app/helper"
	"time"
)

var eventName = "Go Event"
const eventTickets = 50
var remainingTickets uint = 50
var bookings = make([]UserData, 0)

type UserData struct {
	FirstName string
	LastName  string
	Email     string
	Tickets   uint
}

func main() {
	greetUsers()

	for { 
		firstName, lastName, email, userTickets := getUserInput()
		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicketNumber {
			remainingTickets = bookTicket(userTickets, firstName, lastName, email)
			go sendTicket(userTickets, firstName, lastName, email)

			firstNames := FirstNames() 
			fmt.Printf("Here are all the first names of the bookings: %v\n", firstNames)

			if remainingTickets == 0 {
				fmt.Println("Our event is fully booked. Come back next year!")
				break
			}
		} else if !isValidName {
			fmt.Println("The first name or last name you entered is too short.")
		} else if !isValidEmail {
			fmt.Println("The email address you entered doesn't contain an '@' sign.")
		} else if !isValidTicketNumber {
			fmt.Println("The number of tickets you entered is invalid.")
		}
	}
}

func greetUsers() {
	fmt.Printf("Welcome to %v booking application!\n", eventName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n", eventTickets, remainingTickets)
	fmt.Println("Grab your desired tickets now!")
}

func FirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		firstNames = append(firstNames, booking.FirstName)
	}
	return firstNames
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	fmt.Println("Enter your first name:")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name:")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address:")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets you want to book:")
	fmt.Scan(&userTickets)
	return firstName, lastName, email, userTickets
}

func bookTicket(userTickets uint, firstName string, lastName string, email string) uint {
	remainingTickets = remainingTickets - userTickets
	
	var userData = UserData{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Tickets:   userTickets,
	}

	bookings = append(bookings, userData) 
	fmt.Printf("List of bookings: %v\n", bookings)

	fmt.Println("Thank you for booking", userTickets, "tickets! You will receive a confirmation email at", email)
	fmt.Printf("%v tickets remaining for %v\n", remainingTickets, eventName)

	return remainingTickets
}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	var ticket = fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Println("####################")
	fmt.Printf("Sending ticket:\n%v to email address %v\n", ticket, email)
	fmt.Println("####################")
}