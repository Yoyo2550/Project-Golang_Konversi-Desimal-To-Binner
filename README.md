# Project Golang: Konversi Desimal ke Biner

Aplikasi konversi desimal ke biner akan dibuat pada antarmuka teks sederhana dengan fitur utama mengubah bilangan bulat desimal (basis 10) menjadi bilangan biner (basis 2) menggunakan metode pembagian berulang dengan angka 2, termasuk penanganan khusus untuk input bernilai 0. Aplikasi juga melakukan validasi untuk meng-handle error terhadap input konfirmasi pengulangan program selain pilihan "Ya" atau "Tidak". Kesalahan tersebut di-handle dengan menampilkan pesan error serta memperbolehkan user untuk mengisi kembali konfirmasi dengan nilai yang sesuai. Selain itu, ditambahkan juga fitur perulangan sesi konversi yang secara otomatis mereset variabel penampung hasil agar pengguna dapat melakukan konversi berkali-kali secara beruntun tanpa menumpuk hasil sebelumnya.

## Source Code

### DesimalToBinner_With_ErrorFunction.go

```go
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
```

## Cara Menjalankan

Pastikan Go sudah terinstal.

```bash
go run DesimalToBinner_With_ErrorFunction.go
```

## Fitur Program

- Konversi bilangan desimal ke biner.
- Validasi input bilangan.
- Penanganan kesalahan input.
- Penentuan panjang bit output.
- Pengulangan sesi konversi dengan pilihan Ya/Tidak.

## Teknologi

- Bahasa pemrograman: Go (Golang)
- Antarmuka: Command Line Interface (CLI)
