package main

import "fmt"

func main() {
	var jam float64

	fmt.Print("Masukkan jam (0-24): ")
	fmt.Scanln(&jam)

	if jam < 0 || jam > 24 {
		fmt.Println("Jam harus antara 0 sampai 24")
		return
	}

	menit := jam * 60
	detik := menit * 60

	fmt.Println()
	fmt.Println("Hasil konversi:")
	fmt.Printf("%.2f jam = %.0f menit\n", jam, menit)
	fmt.Printf("%.2f jam = %.0f detik\n", jam, detik)
}
