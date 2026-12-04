package main

import (
	"bufio"
	"fmt"
	"image"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	count := map[int]int{}
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		count[id]++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	counts := []image.Point{}
	for id, amount := range count {
		counts = append(counts, image.Point{id, amount})
	}
	slices.SortFunc(counts, func(a, b image.Point) int { return b.Y - a.Y })
	fmt.Println(strconv.Itoa(counts[0].X * counts[1].X * counts[2].X))
}
