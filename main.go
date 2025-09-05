package main

import (
	"fmt"
	"math"
)

const inflationRate = 2.5
func main() {
	var investmentAmount float64
	var years float64
	expectedReturnRate := 5.5

	Outputtext("Investment Amount: ")
	fmt.Scan(&investmentAmount)

	Outputtext("Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	Outputtext("Years: ")
	fmt.Scan(&years)

	futureValue, futureReturnValue := CalculateFutureValue(investmentAmount, expectedReturnRate, years )
	formattedFV := fmt.Sprintf("futureVAlue: %.1f\n", futureValue)
	formattedRFV := fmt.Sprintf("futureReturnValue(adjusted after inflation): %.1f\n", futureReturnValue)

	fmt.Print(formattedFV, formattedRFV)
}

func Outputtext(text string) {
	fmt.Print(text)
}

func CalculateFutureValue(investmentAmount, expectedReturnRate, years float64) (float64, float64) {
	fv := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	rfv := fv / math.Pow(1+inflationRate/100, years)

	return fv,rfv
}
