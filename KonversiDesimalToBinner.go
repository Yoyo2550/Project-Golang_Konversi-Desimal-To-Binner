package main

import "fmt"

func main() {
	var desimal, sisa, bit, i int
	var binner, input string
	var cekLoop, cekDesimal, cekInput, cekError bool
	var err, errScan error
	var sisaInput byte

	cekLoop = true

	for cekLoop {
		//Program Utama
		fmt.Println("=======================")
		fmt.Println("   Desimal -> Binner   ")
		fmt.Println("=======================")

		cekDesimal = true

		for cekDesimal {

			fmt.Print("[?] Desimal : ")
			_, err = fmt.Scanln(&desimal)

			if err != nil {

				fmt.Println("[!] Input Tidak Sesuai")

				cekError = true

				for cekError {

					_, errScan = fmt.Scanf("%c", &sisaInput)

					if errScan != nil || sisaInput == '\n' {
						cekError = false
					}
				}

			} else if desimal < 0 {

				fmt.Println("[!] Input Tidak Sesuai")

			} else {

				cekDesimal = false

			}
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

		binner = ""
		for i = 1; i <= bit; i++ {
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

		//Validasi Input Program Berulang

		cekInput = true

		for cekInput {
			fmt.Print("Ulang lagi [Ya/Tidak] : ")
			_, err = fmt.Scanln(&input)

			if err != nil {

				fmt.Println("[!] Input Tidak Sesuai")

				cekError = true

				for cekError {

					_, err = fmt.Scanf("%c", &sisaInput)

					if err != nil || sisaInput == '\n' {
						cekError = false
					}
				}

			} else if input == "Ya" {
				cekInput = false
				cekLoop = true
			} else if input == "Tidak" {
				cekInput = false
				cekLoop = false
			} else {
				fmt.Println("[!] Input Tidak Sesuai")
			}
		}

	}
	fmt.Println("=======================")
}
