package main

import "fmt"

func main() {
	// 1. Operator Aritmatika
	var a int = 10
	var b int = 3

	fmt.Println("=== Operator Aritmatika ===")
	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Pengurangan:", a-b)
	fmt.Println("Perkalian:", a*b)
	fmt.Println("Pembagian:", a/b)
	fmt.Println("Modulus:", a%b)

	// 2. Operator Perbandingan
	fmt.Println("\n=== Operator Perbandingan ===")
	fmt.Println("Sama dengan:", a == b)
	fmt.Println("Tidak sama dengan:", a != b)
	fmt.Println("Lebih besar:", a > b)
	fmt.Println("Lebih kecil:", a < b)
	fmt.Println("Lebih besar sama dengan:", a >= b)
	fmt.Println("Lebih kecil sama dengan:", a <= b)

	// 3. Operator Logika
	var x bool = true
	var y bool = false

	fmt.Println("\n=== Operator Logika ===")
	fmt.Println("AND:", x && y)
	fmt.Println("OR:", x || y)
	fmt.Println("NOT:", !x)

	// 4. Operator Penugasan
	var angka int = 10

	fmt.Println("\n=== Operator Penugasan ===")
	angka += 5
	fmt.Println("Tambah:", angka)

	angka -= 3
	fmt.Println("Kurang:", angka)

	angka *= 2
	fmt.Println("Kali:", angka)

	angka /= 4
	fmt.Println("Bagi:", angka)

	angka %= 3
	fmt.Println("Modulus:", angka)

	// 5. Operator Increment dan Decrement
	var nomor int = 5

	fmt.Println("\n=== Increment dan Decrement ===")
	nomor++
	fmt.Println("Increment:", nomor)

	nomor--
	fmt.Println("Decrement:", nomor)
}
