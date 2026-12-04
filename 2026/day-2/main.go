package main

import (
	"fmt"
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
	// in loop, read destination
	// move current_pos to destination, record length moved
	fmt.Println(points)
	for {
		_, err := fi.Read(b)
		if err != nil && !errors.Is(err, io.EOF) {
			fmt.Println(err)
			break
		}
		
		// if current_point == incoming destination, move 6
		// no update needed since we're technically at the same point

		if points[currIndex] == string(b) {
			d += 6
		} else {
			// find the index of the next point to jump to
			for i, pt := range points {
				if pt == string(b) {
					// fmt.Println(i)
					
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

	// fmt.Println(slice)
}
