package main

import (
	"fmt"
	"os"
)

func loadBanner() string {

	fmt.Println("\n")
	data, err := os.ReadFile("./statics/banner.txt")
	if err != nil {
		fmt.Println("❌ Failed to load banner. Contact: @arsenik.dev")
		fmt.Println("🧠 Error details:", err)

		os.Exit(1)
	}
	return string(data)
}
