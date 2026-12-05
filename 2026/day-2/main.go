package main

import (
	"fmt"
	"strings"
	"os"
	"io"
	"errors"
)

func main() {
	fi , err := os.Open("./data.txt")
	if err != nil {
		panic(err)
	}
	defer fi.Close()

	b := make([]byte, 1)
	d := 0
	points := [6]string{"r", "o", "y", "g", "b", "v"} 
	currIndex := 0
	// start at r 
	// move current_pos to destination, record length moved
	fmt.Println(points)
	for {
		_, err := fi.Read(b)
		if err != nil && !errors.Is(err, io.EOF) {
			fmt.Println(err)
			break
		}
		
		// pt1
		if points[currIndex] == string(b) {
			d += 6
		} else {
			// find the index of the next point to jump to
			for i, pt := range points {
				if pt == string(b) {
					// if ci is behind p, jump to p, add to d
					if currIndex < i {
						d += (i - currIndex)
						currIndex = i
					} else {
						d += len(points) - (currIndex - i)
						currIndex = i
					}
				}
			}
		}
		// fmt.Println(currIndex, points[currIndex], string(b), d)
		// fmt.Printf("\n")


		if err != nil {
			break
		}
	}

	// pt2
	d2 := 0 // dist

	
	data, err:= os.ReadFile("./data.txt")
	if err != nil {
		panic(err)
	}

	arr := strings.Split(strings.TrimSpace(string(data)), "")
	arr = append([]string{"r"}, arr...)
	fmt.Println(arr)
	n := len(data) - 1
	m := make(map[string]int)
	for i, n := range points {
		m[string(n)] = i
	}

	best := 0

	for l := range n {
		r := l + 1
		if arr[l] == arr[r] {
			d2 += 6
			continue
		}

		// for each r, calculate how far it is (index-wise)
		// check if we need to update the best value so far
		// swap l and r and add to d2
		for r < len(arr) - 1 {
			// compare the indices using the map
			diff := m[arr[r]] - m[arr[l]]
			// update best 
			best = max(best, diff)
			// increment r
			fmt.Println(arr[l], ":", l, "     ", arr[r], ":", r)
			fmt.Println("best option so far", best)
			r++
		}
		d += best
	}

	fmt.Println(d2)
}
