package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	resp, err := http.Get("https://lolalytics.com/lol/annie/build/?tier=grandmaster_plus")
	if err != nil {
		log.Fatal(err) // ends the program so io.ReadAll doesn't run on an empty response
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatal("unexpected status code: ", resp.StatusCode)
	}

	fmt.Printf("status code: %d\n", resp.StatusCode)

	data, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("annie.html", data, 0644)
	if err != nil {
		log.Fatal(err)
	}
}
