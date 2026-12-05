package metaget

import (
	"fmt"
	"os"
	"regexp"
)

func Pullvalue(filename string) ([]string, error) {

	r, err := regexp.Compile(`([[:alpha:]]+)</a> .*? has a (\d+\.\d+)% win rate in`)
	if err != nil {
		return []string{}, err
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return []string{}, err
	}

	htmlString := string(data)

	matches := r.FindStringSubmatch(htmlString)

	switch len(matches) {
	case 0:
		return []string{}, fmt.Errorf("no matches found")
	}

	return []string{matches[1], matches[2]}, nil
}
