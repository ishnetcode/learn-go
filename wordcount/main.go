package main

import (
	"fmt"
	"strings"
)

func main() {
	// Slice: a growable list
	langs := strings.Fields("go is fun")
	langs = append(langs, "today")

	// range: loop with index and value (_ ignores the index)
	for _, word := range langs {
		fmt.Println(word)
	}

	// Map: key-value lookup
	ages := map[string]int{"Ana": 30}
	ages["Ben"] = 25
	fmt.Println(ages["Ana"])
	fmt.Println(ages["Zoe"]) // Zoe isn't in the map!
}