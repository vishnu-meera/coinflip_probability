package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

func main() {

	if len(os.Args) < 4 {
		fmt.Println("Usage: go run main.go <total flips> <step for graph> <bias>")
		return
	}

	total_flips, _ := strconv.Atoi(os.Args[1])
	step, _ := strconv.Atoi(os.Args[2])
	bias, _ := strconv.ParseFloat(os.Args[3], 64)

	filename := "coin_flip.csv"

	if _, err := os.Stat(filename); err == nil {
		os.Remove(filename)
	}
	rand.Seed(time.Now().UnixNano())

	var headcount int
	var data [][]string
	data = append(data, []string{"Flips", "HeadsRatio"})

	for i := 1; i <= total_flips; i++ {
		if rand.Float64() < bias {
			headcount++
		}
		if i%step == 0 {
			headRatio := float64(headcount)/float64(i)
			fmt.Println(headRatio)
			data = append(data, []string{strconv.Itoa(i), fmt.Sprintf("%.6f", headRatio)})
		}
	}

	file, err:= os.Create(filename)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	writer.WriteAll(data)

	fmt.Printf("✅ CSV generated: %s\n", filename)
}