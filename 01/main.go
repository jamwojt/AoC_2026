package main

import (
	"strconv"
	"slices"
	"fmt"
	"os"
	"bufio"
)

type Entry struct {
	key string
	value int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	fileScanner := bufio.NewScanner(file)

	freqs := make(map[string]int)

	for fileScanner.Scan() {
		content := fileScanner.Text()
		freqs[content] += 1
	}
	if err := fileScanner.Err(); err != nil {
		panic(err)
	}

	entries := make([]Entry, 0, len(freqs))
	for k := range freqs {
		entry := Entry{
			key: k,
			value: freqs[k],
		}
		entries = append(entries, entry)
	}

	slices.SortFunc(entries, func(a, b Entry) int {return a.value - b.value})

	fmt.Println(entries[:10])

	num1, err := strconv.Atoi(entries[0].key) 
	if err != nil {
		panic(err)
	}
	num2, err := strconv.Atoi(entries[1].key) 
	if err != nil {
		panic(err)
	}
	num3, err := strconv.Atoi(entries[2].key)
	if err != nil {
		panic(err)
	}

	fmt.Println(num1 * num2 * num3)
}
