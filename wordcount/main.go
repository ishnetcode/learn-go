package main // every executable Go program lives in package main

import ( // import brings in code from other packages
	"fmt"    // fmt gives us functions for printing to the console
	"strings" // strings gives us helper functions for working with text
)

// countWords takes a string and returns a map counting how many times each word appears.
// func declares a function; countWords is its name; (text string) is the parameter
// (named "text", of type string); map[string]int is the return type: a map whose
// keys are strings and whose values are ints.
func countWords(text string) map[string]int {
	counts := map[string]int{} // := declares and initializes a variable; this creates an empty map[string]int

	// strings.Fields splits text into a slice of words, breaking on whitespace.
	// for _, word := range ... loops over that slice; _ discards the index,
	// word holds each element (one word per iteration).
	for _, word := range strings.Fields(text) {
		counts[word]++ // look up word's current count in the map and increment it by 1 (starts at 0 if missing)
	}

	return counts // send the finished map back to whoever called countWords
}

// main is the entry point: Go runs this function automatically when the program starts.
func main() {
	// call countWords with a sample sentence, then print the resulting map to the console
	fmt.Println(countWords("the cat and the dog and the bird"))
}
