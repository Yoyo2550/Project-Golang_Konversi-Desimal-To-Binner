package main

import (
	"fmt"
)

func main() {
	var desimal int
	var sisa int
	var hasil string
	var input string
	var karakter rune
	var adaInput bool
	var valid = true

	fmt.Println("=======================")
	fmt.Println("   Desimal -> Binner   ")
	fmt.Println("=======================")

	for valid {
		var desimalValid = false

		for !desimalValid {
			fmt.Print("[?] Desimal : ")
			desimal = 0
			adaInput = false
			desimalValid = true

			var cekAngka = true

			for cekAngka {
				karakter = 0
				fmt.Scanf("%c", &karakter)
				if karakter == 0 || karakter == '\n' {
					cekAngka = false
				} else if karakter != '\r' {
					adaInput = true
					if karakter < '0' || karakter > '9' {
						desimalValid = false
					} else if desimalValid {
						desimal = desimal*10 + int(karakter-'0')
					}
				}
			}

			if karakter == 0 && !adaInput {
				return
			}

			if !adaInput || !desimalValid {
				desimalValid = false
				fmt.Println("[!] Input Tidak Sesuai")
			}
		}

		hasil = ""

		if desimal == 0 {
			hasil = "0"
		}

		for desimal > 0 {
			sisa = desimal % 2
			desimal = desimal / 2
			hasil = fmt.Sprintf("%d", sisa) + hasil
		}

		fmt.Println("[+] Binner  :", hasil)
		fmt.Println("=======================")

		var inputValid = true

		for inputValid {
			fmt.Print("Ulang lagi [Ya/Tidak] : ")
			input = ""

			var bacaInput = true

			for bacaInput {
				karakter = 0
				fmt.Scanf("%c", &karakter)
				if karakter == 0 || karakter == '\n' {
					bacaInput = false
				} else if karakter != '\r' {
					input += string(karakter)
				}
			}

			if karakter == 0 && input == "" {
				return
			}

			if input == "Ya" {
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
