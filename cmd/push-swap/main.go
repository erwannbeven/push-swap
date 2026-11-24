package main

import (
	"fmt"
	"os"

	"push-swap/pushswap"
)

func main() {
	if len(os.Args) < 2 {
		return // aucun argument : rien à afficher
	}

	nums, err := pushswap.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	for _, instr := range pushswap.Sort(nums) {
		fmt.Println(instr)
	}
}
