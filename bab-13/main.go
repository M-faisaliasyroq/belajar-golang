package main

import "fmt"

// 1. Membuat Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Membuat Struct Manusia
type Manusia struct {
	Nama string
}

// 3. Membuat Struct Robot
type Robot struct {
	Kode string
}

// 4. Method untuk Manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// 5. Method untuk Robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 6. Function menggunakan Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 7. Interface Kosong
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	// Membuat objek Manusia
	fmt.Println("=== INTERFACE ===")

	manusia := Manusia{
		Nama: "Fais",
	}

	robot := Robot{
		Kode: "RX-01",
	}

	// Menggunakan Interface
	Gerakkan(manusia)
	Gerakkan(robot)

	// Interface Kosong
	fmt.Println("\n=== INTERFACE KOSONG ===")

	CetakData("Belajar Golang")
	CetakData(100)
	CetakData(true)
	CetakData(175.5)

	// 8. Type Assertion
	fmt.Println("\n=== TYPE ASSERTION ===")

	var data interface{} = "Halo Golang"

	teks, ok := data.(string)

	if ok {
		fmt.Println("Data string:", teks)
	} else {
		fmt.Println("Bukan string")
	}

	// 9. Type Switch
	fmt.Println("\n=== TYPE SWITCH ===")

	var nilai interface{} = 100

	switch v := nilai.(type) {
	case string:
		fmt.Println("Tipe data: String", v)
	case int:
		fmt.Println("Tipe data: Integer", v)
	case bool:
		fmt.Println("Tipe data: Boolean", v)
	default:
		fmt.Println("Tipe data lainnya")
	}
}
