package main

import "fmt"

// 1. Membuat Struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// 2. Method sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Println("Halo, nama saya", m.Nama)
	fmt.Println("Umur saya", m.Umur, "tahun")
}

// 3. Method dengan parameter
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
	fmt.Println("Nama sementara:", m.Nama)
}

// 4. Method dengan return value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 5. Method dengan Value Receiver
func (m Mahasiswa) UbahNamaValue(nama string) {
	m.Nama = nama
}

// 6. Method dengan Pointer Receiver
func (m *Mahasiswa) UbahNamaPointer(nama string) {
	m.Nama = nama
}

func main() {
	// Membuat objek Struct
	mhs := Mahasiswa{
		Nama: "Fais",
		Umur: 17,
	}

	// 1. Memanggil Method
	fmt.Println("=== METHOD SEDERHANA ===")
	mhs.Perkenalan()

	// 2. Method dengan Parameter
	fmt.Println("\n=== METHOD PARAMETER ===")
	mhs.UbahNamaBaru("Andi")

	// 3. Method dengan Return Value
	fmt.Println("\n=== METHOD RETURN ===")
	tahunLahir := mhs.TahunLahir(2026)
	fmt.Println("Perkiraan tahun lahir:", tahunLahir)

	// 4. Value Receiver
	fmt.Println("\n=== VALUE RECEIVER ===")
	mhs.UbahNamaValue("Budi")
	fmt.Println("Nama asli:", mhs.Nama)

	// 5. Pointer Receiver
	fmt.Println("\n=== POINTER RECEIVER ===")
	mhs.UbahNamaPointer("Rizky")
	fmt.Println("Nama setelah diubah:", mhs.Nama)
}
