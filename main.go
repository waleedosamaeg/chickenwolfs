package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	banner := loadBanner()
	fmt.Println(banner)
	accounts := loadData()
	fmt.Println("-------------------------------------------------------------------------------------------")
	fmt.Printf(`						%v accounts 		`, len(accounts))
	fmt.Println()
	fmt.Println("-------------------------------------------------------------------------------------------")
	fmt.Println()
	fmt.Println("-------------------------------------------------------------------------------------------")
	fmt.Printf("%-30s | %-30s | %-50s\n", "Username", "Password", "Email")
	fmt.Println("-------------------------------------------------------------------------------------------")
	for _, acc := range accounts {
		if acc.Username != "NULL" && acc.Password != "NULL" {
			fmt.Printf("%-30s | %-30s | %-50s\n", acc.Username, acc.Password, acc.Email)

		}
	}

	fmt.Println("Hit any button to Exit  ...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')

}
