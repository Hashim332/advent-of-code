package main

import (
	"fmt"
	"os"
	"bufio"
	"sort"
	"strconv"
)

func main() {
	fi , err := os.Open("./data.txt")
	if err != nil {
		panic(err)
	}
	defer fi.Close()
	
	freqs := make(map[string]int) 
	scanner := bufio.NewScanner(fi)

	for scanner.Scan() {
		freqs[scanner.Text()]++
	}

	// define a kv pair struct
	type kv struct {
		Key string
		Value int
	}

	// define a slice that will contain kv's
	var sortedFs []kv
	// loop through freqs and add kv structs to sortedFs slice
	for k, v := range freqs {
		sortedFs = append(sortedFs, kv{k, v})
	}

	// sort the slice by the Value of each kv struct by also pasortedFsing a custom lesortedFs fn
	sort.Slice(sortedFs, func(i, j int) bool {
		return sortedFs[i].Value > sortedFs[j].Value
	})

	total := 1
	for _, kv := range sortedFs[:3] {
		keyInt, err := strconv.Atoi(kv.Key)
		if err != nil {
			panic(err)
		}
		total *= keyInt 
	}

	total2 := 1
	for _, kv := range sortedFs[len(sortedFs) - 3:] {
		keyInt, err := strconv.Atoi(kv.Key)
		if err != nil {
			panic(err)
		}
		total2 *= keyInt
	}
	fmt.Println("Total pt1 =", total)

	fmt.Println("Total pt2 =", total2)
	
}
