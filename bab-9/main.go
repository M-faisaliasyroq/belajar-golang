package main

import "fmt"

// 3. Function dengan pointer
func ubahNilai(x *int) {
	*x = 100
}

func main() {
	// 1. Mengambil alamat variabel (&)
	fmt.Println("=== MENGAMBIL ALAMAT ===")

	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	// 2. Mengakses nilai melalui pointer (*)
	fmt.Println("\n=== MENGAKSES NILAI POINTER ===")

	fmt.Println("Nilai melalui pointer:", *ptr)

	// 3. Mengubah nilai menggunakan pointer
	fmt.Println("\n=== MENGUBAH NILAI POINTER ===")

	fmt.Println("Sebelum diubah:", angka)

	*ptr = 50

	fmt.Println("Sesudah diubah:", angka)

	// 4. Function tanpa pointer
	fmt.Println("\n=== TANPA POINTER ===")

	nilai := 10

	ubahBiasa := func(x int) {
		x = 100
	}

	ubahBiasa(nilai)

	fmt.Println("Nilai:", nilai)

	// 5. Function dengan pointer
	fmt.Println("\n=== DENGAN POINTER ===")

	ubahNilai(&nilai)

	fmt.Println("Nilai:", nilai)

	// 6. Pointer menggunakan new()
	fmt.Println("\n=== POINTER NEW ===")

	angkaBaru := new(int)
	*angkaBaru = 200

	fmt.Println("Nilai:", *angkaBaru)
	fmt.Println("Alamat:", angkaBaru)

	// 7. Pointer dengan Zero Value (nil)
	fmt.Println("\n=== POINTER NIL ===")

	var data *int

	fmt.Println("Nilai pointer:", data)

	if data == nil {
		fmt.Println("Pointer belum menunjuk ke alamat mana pun")
	}
}
