package main

import "fmt"

func validateLoanPeriod(days int) (bool, string) {
	const MaxLoanDays = 30
	switch {
	case days < 0:
		return false, "a loan period cannot be negative"
	case days == 0:
		return false, "a loan must last at least 1 day"
	case days > MaxLoanDays:
		return false, "the maximum is 30 days"
	default:
		return true, "ok"
	}
}

func report(days int) {
	if ok, reason := validateLoanPeriod(days); ok {
		fmt.Printf("%4d days: %-4s\n", days, "VALID")
	} else {
		fmt.Printf("%4d days: %-4s (%s)\n", days, "INVALID", reason)
	}
}

func main() {
	report(14)
	report(1)
	report(30)
	report(0)
	report(-5)
	report(45)
}
