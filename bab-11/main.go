package main

import "fmt"

// 1. Membuat Struct Mahasiswa
type Mahasiswa struct {
	Nama  string
	Umur  int
	Kelas string
	Aktif bool
}

// 2. Membuat Struct Alamat
type Alamat struct {
	Kota  string
	Jalan string
}

// 3. Struct di dalam Struct
type Pelajar struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

// 4. Function menggunakan Pointer
func ubahUmur(m *Mahasiswa) {
	m.Umur = 20
}

func main() {
	// 1. Membuat variabel dari Struct
	fmt.Println("=== STRUCT DASAR ===")

	var mhs1 Mahasiswa

	mhs1.Nama = "Fais"
	mhs1.Umur = 17
	mhs1.Kelas = "XI RPL"
	mhs1.Aktif = true

	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Umur:", mhs1.Umur)
	fmt.Println("Kelas:", mhs1.Kelas)
	fmt.Println("Aktif:", mhs1.Aktif)

	// 2. Struct Literal
	fmt.Println("\n=== STRUCT LITERAL ===")

	mhs2 := Mahasiswa{
		Nama:  "Andi",
		Umur:  18,
		Kelas: "XI RPL",
		Aktif: true,
	}

	fmt.Println("Data Mahasiswa:", mhs2)

	// 3. Mengakses Field Struct
	fmt.Println("\n=== AKSES FIELD ===")

	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Kelas:", mhs2.Kelas)

	// 4. Struct di dalam Struct
	fmt.Println("\n=== NESTED STRUCT ===")

	pelajar := Pelajar{
		Nama: "Budi",
		Umur: 18,
		Alamat: Alamat{
			Kota:  "Subang",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println("Nama:", pelajar.Nama)
	fmt.Println("Kota:", pelajar.Alamat.Kota)
	fmt.Println("Jalan:", pelajar.Alamat.Jalan)

	// 5. Pointer ke Struct
	fmt.Println("\n=== POINTER STRUCT ===")

	fmt.Println("Umur sebelum diubah:", mhs1.Umur)

	ubahUmur(&mhs1)

	fmt.Println("Umur setelah diubah:", mhs1.Umur)
}
