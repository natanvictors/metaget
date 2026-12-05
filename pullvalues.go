package metaget

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Reads a HTML string and pull the values indicated by a regexp literal
func Pullvalue(str string, r *regexp.Regexp) ([]string, error) {

	matches := r.FindStringSubmatch(str)

	switch len(matches) {
	case 0:
		return []string{}, fmt.Errorf("no matches found for %s literal", r.String())
	}

	return matches, nil
}

// Parse string type games value and calculate number of wins based on a win rate string
func GamesAndWins(wr string, games string, separator string) (int, int, error) {
	winrateFloat, err := strconv.ParseFloat(wr, 64)
	if err != nil {
		return 0, 0, err
	}

	sepGames := strings.Split(games, separator)
	games = strings.Join(sepGames, "")

	gamesInt, err := strconv.Atoi(games)
	if err != nil {
		return 0, 0, err
	}

	totalWins := float64(gamesInt) * (winrateFloat / 100)

	return gamesInt, int(math.Round(totalWins)), nil
}
