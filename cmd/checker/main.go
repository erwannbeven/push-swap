package main

import (
	"bufio"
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
		return // pas d'argument : on n'affiche rien
	}

	nums, err := pushswap.Parse(os.Args[1:])
	if err != nil {
		fail()
	}
	if len(nums) == 0 {
		return
	}

	st := pushswap.New(nums)

	// On lit TOUTES les instructions avant de les exécuter
	var instrs []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" { // on ignore les lignes vides
			continue
		}
		instrs = append(instrs, line)
	}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" { // on ignore les lignes vides
			continue
		}
		instrs = append(instrs, line)
	}
	if err := scanner.Err(); err != nil {
		fail()
	}

	for _, in := range instrs {
		if err := st.Exec(in); err != nil {
			fail()
		}
	}

	if st.IsSorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}
