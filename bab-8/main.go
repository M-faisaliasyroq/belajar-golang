package main

import "fmt"

// 1. Function sederhana
func sapa() {
	fmt.Println("Halo, selamat belajar Golang!")
}

// 2. Function dengan parameter
func halo(nama string) {
	fmt.Println("Halo,", nama)
}

// 3. Function dengan beberapa parameter
func tambah(a int, b int) {
	fmt.Println("Hasil penjumlahan:", a+b)
}

// 4. Function dengan return value
func kali(a int, b int) int {
	return a * b
}

// 5. Function dengan multiple return value
func hitung(a int, b int) (int, int) {
	return a + b, a * b
}

// 6. Function dengan named return
func bagi(a int, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	// Memanggil function sederhana
	fmt.Println("=== FUNCTION SEDERHANA ===")
	sapa()

	// Function dengan parameter
	fmt.Println("\n=== FUNCTION PARAMETER ===")
	halo("Fais")

	// Function dengan beberapa parameter
	fmt.Println("\n=== MULTIPLE PARAMETER ===")
	tambah(10, 5)

	// Function dengan return value
	fmt.Println("\n=== RETURN VALUE ===")
	hasilKali := kali(4, 5)
	fmt.Println("Hasil perkalian:", hasilKali)

	// Function dengan multiple return value
	fmt.Println("\n=== MULTIPLE RETURN ===")
	jumlah, perkalian := hitung(10, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// Function dengan named return
	fmt.Println("\n=== NAMED RETURN ===")
	hasilBagi := bagi(20, 4)
	fmt.Println("Hasil pembagian:", hasilBagi)

	// 7. Function sebagai value
	fmt.Println("\n=== FUNCTION AS VALUE ===")
	ucapan := func(nama string) {
		fmt.Println("Selamat belajar,", nama)
	}

	ucapan("Fais")
}
