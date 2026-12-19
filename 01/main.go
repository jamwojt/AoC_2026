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


func moveToEntries(freqs map[string]int) []Entry {
	entries := make([]Entry, 0, len(freqs))
	for k := range freqs {
		entry := Entry{
			key: k,
			value: freqs[k],
		}
		entries = append(entries, entry)
	}

	return entries
}

func top3Product(entries []Entry) (int, error) {
	num1, err := strconv.Atoi(entries[0].key) 
	if err != nil {
		return 0, err
	}
	num2, err := strconv.Atoi(entries[1].key) 
	if err != nil {
		return 0, err
	}
	num3, err := strconv.Atoi(entries[2].key)
	if err != nil {
		return 0, err
	}

	return num1 * num2 * num3, nil
}

func sortSlice(slice []Entry, ascending bool) []Entry {
	var sortFunc func(a, b Entry) int
	if ascending == true {
		sortFunc = func(a, b Entry) int {return a.value - b.value}
	} else {
		sortFunc = func(a, b Entry) int {return b.value - a.value}
	}

	slices.SortFunc(slice, sortFunc)

	return slice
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

	entries := moveToEntries(freqs)

	sortSlice(entries, false)
	maxResult, err := top3Product(entries)
	if err != nil {
		panic(err)
	}

	sortSlice(entries, true)
	minResult, err := top3Product(entries)
	if err != nil {
		panic(err)
	}

	fmt.Println("First task's result: ", maxResult)
	fmt.Println("Second task's result: ", minResult)
}
