package main

import (
	"example.com/banking-system/file"
	"fmt"
)

const balanceFilePath = "balance.txt"

func main() {

	var choice int

	var initialBalance = file.ReadValue(balanceFilePath)
	fmt.Println("Welcome to Go banking")
	communication()

	for {

		fmt.Print("Enter the choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Println("Your current balance is", initialBalance)

		case 2:
			var amount float64
			fmt.Print("Please enter the amount you want to deposit: ")
			fmt.Scan(&amount)
			if amount <= 0 {

				fmt.Print("Invalid amount. Please enter the amount greater than 0.")
				return
			}

			initialBalance += amount
			file.WriteValue(initialBalance, balanceFilePath)
			fmt.Println("Balance updated: ", initialBalance)
		case 3:
			var amount float64
			fmt.Print("Please enter the amount you want to withdraw: ")
			fmt.Scan(&amount)
			if amount <= 0 {
				fmt.Print("Invalid amount. Please enter the amount greater than 0.")
				return
			}
			if amount > initialBalance {
				fmt.Print("Invalid amount. You can't withdraw more than you have.")
				return
			}
			initialBalance -= amount
			file.WriteValue(initialBalance, balanceFilePath)
			fmt.Println("Balance updated: ", initialBalance)

		default:
			fmt.Println("Goodbye!!")
			fmt.Println("Thanks choosing our banking services.")
			return
		}
	}
}
