package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Data struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
	Email    string `json:"Email"`
}

type In struct {
	Accounts []Data `json:"WolfsCo-Accounts-Sample"`
}

func loadData() []Data {

	data, err := os.ReadFile("./statics/data.json")
	if err != nil {
		fmt.Println("❌ Failed to load data :", err)
		os.Exit(1)
	}

	var result In
	err = json.Unmarshal(data, &result)

	if err != nil {
		fmt.Println("❌ Failed to parse data :", err)
		os.Exit(1)
	}

	return result.Accounts
}
