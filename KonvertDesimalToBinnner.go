package main

import (
	"fmt"
)

func main() {
	var desimal, sisa, bit int
	var input, binner string
	var sisaInput byte
	var err error
	var valid = true

	fmt.Println("=======================")
	fmt.Println("   Desimal -> Binner   ")
	fmt.Println("=======================")

	for valid {
		var desimalValid = true

		for desimalValid {

			fmt.Print("[?] Desimal : ")
			_, err = fmt.Scanln(&desimal)

			if err != nil {

				var cekError = true

				for cekError {
					_, errScan := fmt.Scanf("%c", &sisaInput)
					if errScan != nil || sisaInput == '\n' {
						cekError = false
					}

				}
				fmt.Println("[!] Input Tidak Sesuai")
			} else if desimal < 0 {
				fmt.Println("[!] Input Tidak Sesuai")
			} else {
				desimalValid = false
			}
		}

		binner = ""

		if desimal == 0 {
			binner = "0"
		}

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

		var inputValid = true

		for inputValid {
			fmt.Print("Ulang lagi [Ya/Tidak] : ")
			_, err = fmt.Scanln(&input)

			if err != nil {
				var cekErorr = false
				for !cekErorr {
					_, errScan := fmt.Scanf("%c", &sisaInput)
					if errScan != nil || sisaInput == '\n' {
						cekErorr = true
					}
				}
				fmt.Println("[!]Input Tidak Sesuai")
			} else if input == "Ya" {
				valid = true
				inputValid = false
			} else if input == "Tidak" {
				valid = false
				inputValid = false
			} else {
				fmt.Println("[!]Input Tidak Sesuai")
			}
		}

		fmt.Println("=======================")
	}
}
