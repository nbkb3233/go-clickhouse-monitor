package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// The ClickHouse ping endpoint should return HTTP 200.
func isOnline(status int) bool {
	return status == http.StatusOK
}

func main() {
	url := "http://127.0.0.1:8123/ping"

	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(url)

	if err != nil {
		fmt.Println("Cannot connect to ClickHouse:", err)
		os.Exit(1)
	}

	response.Body.Close()

	if isOnline(response.StatusCode) {
		fmt.Println("ClickHouse HTTP endpoint is online")
	} else {
		fmt.Println("ClickHouse ping failed. Status:", response.StatusCode)
		os.Exit(1)
	}
}
