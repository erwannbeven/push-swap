package main

import (
	"fmt"
	"os"

	"push-swap/pushswap"
)

func fail() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		return // aucun argument : rien à afficher
	}

	nums, err := pushswap.Parse(os.Args[1:])
	if err != nil {
		fail()
	}
	if len(nums) == 0 {
		return
	}

	// On lit toutes les instructions avant de les exécuter (exigence du sujet).
	instrs, err := pushswap.ReadInstructions(os.Stdin)
	if err != nil {
		fail()
	}

	st := pushswap.New(nums)
	if err := st.Run(instrs); err != nil {
		fail()
	}

	if st.IsSorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}
