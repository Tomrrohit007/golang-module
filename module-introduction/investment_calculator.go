package main

import (
	"fmt"
	"math"
)

func main() {

	var principleAmount, expectedReturnRate, years, inflation float64
	fmt.Print("Investment Amount: ", )
	fmt.Scan(&principleAmount)

	fmt.Print("Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	fmt.Print("Years: ")
	fmt.Scan(&years)

	fmt.Print("Inflation: ")
	fmt.Scan(&inflation)

	realReturnRate := (1+ expectedReturnRate/100)/(1+ inflation/100) - 1

	realFutureReturns :=  principleAmount * math.Pow(1 + realReturnRate, years)

	fmt.Println(realFutureReturns)

}
