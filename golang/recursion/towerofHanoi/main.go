package main

import "fmt"

func main() {
	PrintWaysToSolveTower(3, "A", "B", "C")
}

func PrintWaysToSolveTower(disc int, source, auxilary, destination string) {
	if disc == 1 {
		fmt.Println(fmt.Sprintf("Move Disc %d from %s to %s", disc, source, destination))
		return
	}

	PrintWaysToSolveTower(disc-1, source, destination, auxilary)
	fmt.Println(fmt.Sprintf("Move Disc %d from %s to %s", disc, source, destination))
	PrintWaysToSolveTower(disc-1, auxilary, source, destination)

}
