package main

import "fmt"

func main() {
	// 1. Deklarasi variabel menggunakan var
	var nama string = "Fais"
	var umur int = 17
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. Type Inference
	var kota = "Subang"
	var nilai = 90
	fmt.Println("Kota:", kota)
	fmt.Println("Nilai:", nilai)

	// 3. Short Declaration
	hobi := "Belajar Golang"
	aktif := true
	fmt.Println("Hobi:", hobi)
	fmt.Println("Aktif:", aktif)

	// 4. Multiple Declaration
	var a, b, c int = 10, 20, 30
	fmt.Println("A:", a)
	fmt.Println("B:", b)
	fmt.Println("C:", c)

	// 5. Mengubah nilai variabel
	var saldo int = 10000
	saldo = 15000
	fmt.Println("Saldo:", saldo)

	// 6. Zero Value
	var angka int
	fmt.Println("Zero Value:", angka)

	// 7. Konversi tipe data
	var x int = 10
	var y float64 = float64(x)
	fmt.Println("Hasil konversi:", y)
}
