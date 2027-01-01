package utils

import (
	_ "embed"
	"strings"
)

// dictionary.txt is the public domain ENABLE word list
// (https://github.com/dolph/dictionary) filtered to 7-9 letter
// words, the only lengths that can beat a 6-9 letter seed word.
//
//go:embed dictionary.txt
var dictionary string

var Dictionary = strings.Fields(dictionary)
