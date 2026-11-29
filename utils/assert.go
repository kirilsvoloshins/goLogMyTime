package utils

import (
	"fmt"
	"os"
)

func Assert(condition bool, message string) {
	if !condition {
		fmt.Printf("Assertion error: %v \n", message)
		os.Exit(2)
	}
}

func AssertQuery(condition bool, query string, err error) {
	if !condition {
		fmt.Printf("failed to execute: %s : %v \n", query, err)
		os.Exit(2)
	}
}
