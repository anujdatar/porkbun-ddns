package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type PorkbunRecord struct {
	ID  string `json:"id"`
	TTL string `json:"ttl"`
}

type PorkbunRetrieveResponse struct {
	Status  string          `json:"status"`
	Records []PorkbunRecord `json:"records"`
}

type PorkbunAccess struct {
	SecretAPI string `json:"secretapikey"`
	API       string `json:"apikey"`
}

func pingPorkbun(url string, jsonData []byte) {
	res, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Println("Error pinging Porkbun: ", err)
		return
	}
	defer res.Body.Close()

	var response PorkbunRetrieveResponse

	body, _ := io.ReadAll(res.Body)

	err = json.Unmarshal(body, &response)

	if err != nil {
		fmt.Println("Error parsing JSON response:", err)
	}

	if response.Status == "SUCCESS" {
		fmt.Println("Ping Successfull")
	} else {
		fmt.Println("Authentication failed. Please check your API keys.")
	}
}

func recordPorkbun(url string, jsonData []byte) (string, string) {
	res, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Println("Error accessing Porkbun records: ", err)
		os.Exit(1)
	}

	defer res.Body.Close()

	var response PorkbunRetrieveResponse

	body, _ := io.ReadAll(res.Body)
	err = json.Unmarshal(body, &response)

	if err != nil {
		fmt.Println("Error parsing JSON response:", err)
		return "", ""
	}

	if response.Status == "SUCCESS" && len(response.Records) > 0 {
		fmt.Println("Fetched record successfully")
		return response.Records[0].ID, response.Records[0].TTL
	} else {
		fmt.Println("Record not found. Please check your domain and subdomain.")
		return "", ""
	}
}

func printBreaker() {
	fmt.Println("-----------------------------------------------")
}

func runSetup() {
	url_ping := fmt.Sprintf("%s/ping", endpoint)
	url_record := fmt.Sprintf("%s/dns/retrieveByNameType/%s/%s/%s", endpoint, domain, record_type, subdomain)

	data := PorkbunAccess{
		SecretAPI: secret_api_key,
		API:       api_key,
	}

	jsonData, _ := json.Marshal(data)

	printBreaker()

	if api_key == "" || secret_api_key == "" {
		fmt.Println("Please enter valid API_KEY/SECRET_API_KEY env variable or API_KEY_FILE/SECRET_API_KEY_FILE secret")
		os.Exit(1)
	}

	fmt.Println("API Key --- OK \n SECRET API Key  ---  OK")

	if domain == "" || subdomain == "" {
		fmt.Println("Please enter valid DOMAIN/SUBDOMAIN env variable or DOMAIN_FILE/SUBDOMAIN_FILE secret")
		os.Exit(1)
	}

	fmt.Println("Domain  ---  OK \n Subdomain  ---  OK")

	if record_type == "A" {
		fmt.Println("Record type to be updated: A (IPv4)")
	} else if record_type == "AAAA" {
		fmt.Println("Record type to be updated: AAAA (IPv6)")
	} else {
		fmt.Println("Unknown record type, assuming A-record (IPv4)")
	}

	pingPorkbun(url_ping, jsonData)
	printBreaker()
	zoneID, ttl := recordPorkbun(url_record, jsonData)
	if zoneID == "" {
		fmt.Println("Error: Could not retrieve Zone ID. Stopping setup.")
		os.Exit(1)
	}
	fmt.Println("Zone ID: ", zoneID, "|| TTL: ", ttl)
	printBreaker()
}
