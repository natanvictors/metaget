package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"

	"github.com/natanvictors/metaget"
)

// <div class="mb-1 font-bold">1,442</div><div class="text-xs text-[#bbbbbb]">Games</div>
// ([[:alpha:]])</a> .?* has a (\d+\.\d+) win rate in

var winrateRegexp = regexp.MustCompile(`([[:alpha:]]+)</a> .*? has a (\d+\.\d+)% win rate in`)
var totalGamesRegexp = regexp.MustCompile(`<div class="mb-1 font-bold">([0-9,]+)</div><div class="text-xs text-\[#bbbbbb\]">Games</div>`)

func main() {
	resp, err := http.Get("https://lolalytics.com/lol/annie/build/?tier=grandmaster_plus")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatal("unexpected status code: ", resp.StatusCode)
	}

	fmt.Printf("status code: %d\n", resp.StatusCode)

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("annie.html", data, 0644)
	if err != nil {
		log.Fatal(err)
	}

	htmlString := string(data)

	vals, err := metaget.Pullvalue(htmlString, winrateRegexp)
	if err != nil {
		log.Fatal(err)
	}

	name := vals[1]
	wr := vals[2]

	vals, err = metaget.Pullvalue(htmlString, totalGamesRegexp)
	if err != nil {
		log.Fatal(err)
	}

	games := vals[1]

	gamesInt, wins, err := metaget.GamesAndWins(wr, games, ",")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(wr, name, gamesInt, wins)
}
