package main

import "fmt"

var pembagi = [3]int{3600, 60, 1}
var satuan = [3]string{"jam", "menit", "detik"}

func bacaAngka(pesan string, min, max int) int {
	var n int
	for {
		n = min - 1
		fmt.Print(pesan)
		fmt.Scanln(&n)
		if n >= min && n <= max {
			return n
		}
		fmt.Println("Error: masukkan angka", min, "sampai", max)
	}
}

func tanyaLagi() string {
	var jawab string
	for {
		jawab = ""
		fmt.Print("Hitung lagi? (y/n): ")
		fmt.Scanln(&jawab)
		if jawab == "y" || jawab == "n" {
			return jawab
		}
		fmt.Println("Error: ketik y atau n.")
	}
}

func detikKeWaktu(total int) {
	sisa := total
	fmt.Print("Hasil: ")
	for i := 0; i < 3; i++ {
		nilai := sisa / pembagi[i]
		sisa = sisa % pembagi[i]
		fmt.Print(nilai, " ", satuan[i], " ")
	}
	fmt.Println()

	jamDesimal := float64(total) / 3600
	fmt.Printf("Setara dengan %.2f jam\n", jamDesimal)
}

func waktuKeDetik() {
	jam := bacaAngka("Jam: ", 0, 999999)
	menit := bacaAngka("Menit (0-59): ", 0, 59)
	detik := bacaAngka("Detik (0-59): ", 0, 59)

	total := jam*3600 + menit*60 + detik

	fmt.Println("Hasil:", jam, "jam", menit, "menit", detik, "detik =", total, "detik")
}

func main() {
	berjalan := true

	for berjalan {
		fmt.Println("=== KONVERSI WAKTU ===")
		fmt.Println("1. Detik ke jam/menit/detik")
		fmt.Println("2. Jam/menit/detik ke detik")
		fmt.Println("0. Keluar")
		pilihan := bacaAngka("Pilih menu: ", 0, 2)

		if pilihan == 0 {
			berjalan = false
		} else {
			if pilihan == 1 {
				total := bacaAngka("Total detik: ", 0, 999999999)
				detikKeWaktu(total)
			} else {
				waktuKeDetik()
			}

			if tanyaLagi() == "n" {
				berjalan = false
			}
		}
	}
	fmt.Println("Selesai.")
}
