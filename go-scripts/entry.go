package main

import (
	"fmt"
	"strconv"
	"time"
)

var (
	endpoint       string
	record_type    string
	api_key        string
	secret_api_key string
	domain         string
	subdomain      string
	ttl            string
	tz             string
	frequency      int
)

func initializeConfigs() {
	endpoint = get_secrets("ENDPOINT")
	record_type = get_secrets("RECORD_TYPE")
	api_key = get_secrets("API_KEY")
	secret_api_key = get_secrets("SECRET_API_KEY")
	domain = get_secrets("DOMAIN")
	subdomain = get_secrets("SUBDOMAIN")
	ttl = get_secrets("TTL")
	tz = get_secrets("TZ")

	freqStr := get_secrets("FREQUENCY")
	if freqStr == "" {
		frequency = 5
	} else {
		val, err := strconv.Atoi(freqStr)
		if err != nil {
			frequency = 5
		} else {
			frequency = val
		}
	}
}

func main() {
	initializeConfigs()

	printBreaker()
	fmt.Printf("Starting Porkbun DDNS. Frequency: %d minutes\n", frequency)
	printBreaker()

	fmt.Println("Running Initial Setup & Validation...")
	runSetup()
	printBreaker()

	for {
		fmt.Println(time.Now().Format("2006-01-02 15:04:05"), ": Checking for IP changes...")

		ddnsUpdate()

		fmt.Printf("Sleeping for %d minutes...\n", frequency)
		time.Sleep(time.Duration(frequency) * time.Minute)
	}
}
