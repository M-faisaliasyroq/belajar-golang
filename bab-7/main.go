package main

import "fmt"

func main() {
	// 1. IF, ELSE IF, ELSE
	fmt.Println("=== IF ELSE ===")

	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else if nilai >= 70 {
		fmt.Println("Nilai C")
	} else {
		fmt.Println("Tidak lulus")
	}

	// 2. SWITCH
	fmt.Println("\n=== SWITCH ===")

	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Selasa":
		fmt.Println("Hari kedua")
	case "Sabtu", "Minggu":
		fmt.Println("Hari libur")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. FOR (Perulangan Standar)
	fmt.Println("\n=== FOR STANDAR ===")

	for i := 1; i <= 5; i++ {
		fmt.Println("Perulangan ke-", i)
	}

	// 4. FOR TANPA KONDISI
	fmt.Println("\n=== FOR TANPA KONDISI ===")

	angka := 1

	for {
		fmt.Println("Angka:", angka)
		angka++

		if angka > 3 {
			break
		}
	}

	// 5. FOR DENGAN RANGE
	fmt.Println("\n=== FOR RANGE ===")

	angkaList := []int{10, 20, 30, 40}

	for index, value := range angkaList {
		fmt.Println("Index:", index, "Nilai:", value)
	}

	// 6. RANGE HANYA MENGAMBIL NILAI
	fmt.Println("\n=== RANGE VALUE ===")

	for _, value := range angkaList {
		fmt.Println("Nilai:", value)
	}
}
