package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {

	var reveune, err1 = userInput("Revenue: ")
	var expenses, err2 = userInput("Expenses: ")
	var taxRate, err3 = userInput("Tax Rate: ")

	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Println(err1)
		return
	}

	ebt := reveune - expenses
	profit := ebt - ebt/taxRate

	ratio := ebt / profit

	writeData(ebt, profit, ratio)

	fmt.Printf("Earning before taxes: %.2f\n", ebt)
	fmt.Printf("Profit: %.2f\n", profit)
	fmt.Printf("Ratio: %.2f\n", ratio)

}

func userInput(textInput string) (float64, error) {
	var userInput float64

	fmt.Print(textInput)
	fmt.Scan(&userInput)
	if userInput <= 0 {
		return 0, errors.New("Value should be more than 0.")
	}
	return userInput, nil
}

func writeData(ebt, profit, ratio float64) {
	var writeString = fmt.Sprintf("Revenue: %.2f\nProfit: %.2f\nRatio: %.5f", ebt, profit, ratio)
	os.WriteFile("profit-data.txt", []byte(writeString), 0644)
}
