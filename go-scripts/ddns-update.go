package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type PorkbunUpdate struct {
	SecretAPI string `json:"secretapikey"`
	API       string `json:"apikey"`
	CurrentIP string `json:"content"`
	TTL       string `json:"ttl"`
}

func fetchURL(url string) string {
	res, err := http.Get(url)

	if err != nil {
		return "Error"
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		return "Error"
	}
	return string(body)
}

func get_ip(record_type string) string {
	urls := []string{"https://ipv4.icanhazip.com/", "https://api.ipify.org", "https://ipv6.icanhazip.com/", "https://api6.ipify.org"}
	curr_ip := ""
	if record_type == "A" {
		urls = urls[0:2]
	} else if record_type == "AAAA" {
		urls = urls[2:]
	} else {
		curr_ip = ""
	}
	for _, url := range urls {
		curr_ip = fetchURL(url)
		if curr_ip != "Error" {
			break
		}
	}

	return curr_ip
}

func update_ip(url string, jsonData []byte) bool {
	res, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Println("Error updating DDNS : ", err)
		return false
	}

	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)
	bodystring := string(body)

	fmt.Println("Porkbun Response:", string(body))

	return strings.Contains(bodystring, "SUCCESS")
}

func get_secrets(KEY string) string {
	file_path := KEY + "_FILE"

	path := os.Getenv(file_path)

	if file_path != "" {
		data, err := os.ReadFile(path)
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return os.Getenv(KEY)
}

func main() {

	endpoint := get_secrets("ENDPOINT") //os.Getenv("ENDPOINT")
	record_type := get_secrets("RECORD_TYPE")
	api_key := get_secrets("API_KEY")
	secret_api_key := get_secrets("SECRET_API_KEY")
	domain := get_secrets("DOMAIN")
	subdomain := get_secrets("SUBDOMAIN")
	ttl := get_secrets("TTL") //os.Getenv("TTL")

	// Set file permissions: 0644 means read/write for owner, read for others
	permissions := os.FileMode(0644)

	curr_ip := get_ip(record_type)

	data := PorkbunUpdate{
		SecretAPI: secret_api_key,
		API:       api_key,
		CurrentIP: curr_ip,
		TTL:       ttl,
	}

	url := fmt.Sprintf("%s/dns/editByNameType/%s/%s/%s", endpoint, domain, record_type, subdomain)
	jsonData, err := json.Marshal(data)
	fmt.Print(data)

	res, err := os.ReadFile("/old_record_ip")
	old_ip := string(res)
	if err != nil {
		fmt.Println("No Old IP record found")
		old_ip = ""
	}

	if curr_ip == old_ip {
		fmt.Println(time.Now(), ":IP unchanged, not updating. IP:", curr_ip)
	} else {
		if update_ip(url, jsonData) {
			os.WriteFile("/old_record_ip", []byte(curr_ip), permissions)
			fmt.Println(time.Now(), ": DDNS update successful. IP: ", curr_ip)
		} else {
			fmt.Println(time.Now(), ": DDNS update failed. IP: ", curr_ip)
		}
	}
}
