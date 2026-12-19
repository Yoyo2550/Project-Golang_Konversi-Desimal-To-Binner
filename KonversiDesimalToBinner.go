package main

import "fmt"

func main() {
	var desimal, sisa, bit int
	var binner string
	binner = ""

	fmt.Println("=======================")
	fmt.Println("   Desimal -> Binner   ")
	fmt.Println("=======================")
	fmt.Print("[?] Desimal : ")
	fmt.Scanln(&desimal)

	if desimal <= 15 {
		bit = 4
	} else if desimal <= 255 {
		bit = 8
	} else if desimal <= 4096 {
		bit = 12
	} else {
		bit = 16
	}

	for i := 1; i <= bit; i++ {
		sisa = desimal % 2
		desimal = desimal / 2
		if sisa == 0 {
			binner = "0" + binner
		} else {
			binner = "1" + binner
		}
	}

	fmt.Println("[+] Binner  :", binner)
	fmt.Println("=======================")
}
