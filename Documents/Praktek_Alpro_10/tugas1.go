package main

import "fmt"

func main() {

	var bp int

	fmt.Print("Berat Parsel (gram): ")
	fmt.Scan(&bp)

	kg := bp / 1000
	gr := bp % 1000
	fmt.Println("Kg: ", kg, " ", "Gram: ", gr)

	biayagr := kg * 10000

	if gr >= 500 {
		gr = gr * 5
	} else {
		gr = gr * 15
	}

	fmt.Println("Detail biaya: ", biayagr, " ", "+", " ", gr)

	if kg >= 10 {
		fmt.Println(biayagr)
	} else {
		fmt.Println(biayagr + gr)
	}
}
