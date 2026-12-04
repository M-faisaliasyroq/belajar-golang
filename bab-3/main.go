package main

import "fmt"

func main() {
	// 1. Integer (bilangan bulat)
	var usia int = 25
	fmt.Println("Usia:", usia)

	// 2. Float32 (bilangan desimal)
	var tinggi float32 = 175.5
	fmt.Println("Tinggi:", tinggi)

	// 3. String (teks)
	var nama string = "Golang"
	fmt.Println("Nama:", nama)

	// String dengan backtick (teks)
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	fmt.Println(pesan)

	// 4. Boolean (true atau false)
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// 5. Default (deklarasi tanpa tipe data)
	belajar := "Belajar Golang"
	umur := 20
	lulus := true

	fmt.Println(belajar)
	fmt.Println(umur)
	fmt.Println(lulus)

	// 6. Zero Value (nilai awal otomatis)
	var angka int
	fmt.Println("Zero Value:", angka)

	// 7. Konversi tipe data
	var x int = 10
	var y float64 = float64(x)

	fmt.Println("Hasil konversi:", y)
}
