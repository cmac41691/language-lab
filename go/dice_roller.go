// Go v1.5
// final version of dice_roller.go
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	min := 1
	max := 6

	for i := 0; i < 5; i++ {

		result := (rand.IntN(max-min+1) + min)
		fmt.Println("You rolled:", result)

	}

}
