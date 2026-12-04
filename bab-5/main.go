package main

import "fmt"

func main() {
	// 1. Konstanta sederhana
	const nama string = "Golang"
	const umur int = 17

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. Konstanta tanpa tipe data
	const phi = 3.14
	const aplikasi = "Belajar Golang"

	fmt.Println("Nilai Phi:", phi)
	fmt.Println("Nama Aplikasi:", aplikasi)

	// 3. Konstanta dengan tipe data
	const nilai int = 100
	const tinggi float64 = 175.5

	fmt.Println("Nilai:", nilai)
	fmt.Println("Tinggi:", tinggi)

	// 4. Grup konstanta
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)

	fmt.Println("Satu:", satu)
	fmt.Println("Dua:", dua)
	fmt.Println("Tiga:", tiga)

	// 5. Menggunakan iota
	const (
		A = iota
		B
		C
	)

	fmt.Println("A:", A)
	fmt.Println("B:", B)
	fmt.Println("C:", C)
}
