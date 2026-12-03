// Package texts provides the practice texts built into the program.
package texts

import (
	_ "embed" // enables the go:embed directive
	"encoding/json"
	"errors"
	"math/rand/v2"
)

//go:embed texts.json
var data []byte

// Random returns one of the texts in texts.json.
func Random() (string, error) {
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "", errors.New("texts.json is empty")
	}
	return list[rand.IntN(len(list))], nil
}
