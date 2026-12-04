package main

import "fmt"

func main() {
	// 1. ARRAY
	fmt.Println("=== ARRAY ===")

	var buah [3]string

	buah[0] = "Apel"
	buah[1] = "Mangga"
	buah[2] = "Jeruk"

	fmt.Println("Daftar buah:", buah)
	fmt.Println("Buah pertama:", buah[0])
	fmt.Println("Jumlah buah:", len(buah))

	// Array dengan deklarasi langsung
	angka := [3]int{10, 20, 30}
	fmt.Println("Daftar angka:", angka)

	// 2. SLICE
	fmt.Println("\n=== SLICE ===")

	nama := []string{"Fais", "Andi", "Budi"}

	fmt.Println("Daftar nama:", nama)
	fmt.Println("Nama pertama:", nama[0])
	fmt.Println("Jumlah nama:", len(nama))

	// Menambahkan data menggunakan append
	nama = append(nama, "Rizky")

	fmt.Println("Setelah ditambah:", nama)

	// Mengambil sebagian data menggunakan slice
	data := nama[1:3]

	fmt.Println("Potongan data:", data)

	// 3. MAP
	fmt.Println("\n=== MAP ===")

	mahasiswa := map[string]string{
		"nama":  "Fais",
		"kelas": "XI RPL",
		"asal":  "Subang",
	}

	fmt.Println("Data mahasiswa:", mahasiswa)
	fmt.Println("Nama:", mahasiswa["nama"])
	fmt.Println("Kelas:", mahasiswa["kelas"])

	// Menambahkan data ke map
	mahasiswa["jurusan"] = "RPL"

	fmt.Println("Setelah ditambah:", mahasiswa)

	// Mengubah data map
	mahasiswa["kelas"] = "XII RPL"

	fmt.Println("Kelas terbaru:", mahasiswa["kelas"])

	// Menghapus data map
	delete(mahasiswa, "asal")

	fmt.Println("Setelah dihapus:", mahasiswa)

	// Mengecek data dalam map
	nilai, tersedia := mahasiswa["nama"]

	fmt.Println("Nilai:", nilai)
	fmt.Println("Data tersedia:", tersedia)

	// 4. PERULANGAN ARRAY
	fmt.Println("\n=== LOOPING ARRAY ===")

	for index, value := range angka {
		fmt.Println("Index:", index, "Nilai:", value)
	}

	// 5. PERULANGAN SLICE
	fmt.Println("\n=== LOOPING SLICE ===")

	for index, value := range nama {
		fmt.Println("Index:", index, "Nama:", value)
	}

	// 6. PERULANGAN MAP
	fmt.Println("\n=== LOOPING MAP ===")

	for key, value := range mahasiswa {
		fmt.Println(key, ":", value)
	}
}
