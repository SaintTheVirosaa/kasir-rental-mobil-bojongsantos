package main

import "fmt"

func main() {
	var namaMobil string
	var ulang rune
	var jumlahMobil, lamaSewa, hargaPerHari int
	var diskon, subTotal, grandTotal float64
	var dapatDiskon, mobilTersedia, cekUlang, inputValid bool
	cekUlang = true
	for cekUlang {
		grandTotal = 0
		fmt.Println("\n=== RENTAL MOBIL BOJONGSANTOS ===")
		fmt.Print("Berapa unit mobil yang ingin disewa? ")
		fmt.Scan(&jumlahMobil)
		for i := 1; i <= jumlahMobil; i++ {
			mobilTersedia = true
			for mobilTersedia {
				fmt.Printf("\n--- Pilihan Unit Mobil ke-%d ---\n", i)
				fmt.Println("SUV   : Pajero (Rp 650.000), Fortuner (Rp 650.000)")
				fmt.Println("MPV   : Avanza (Rp 500.000), Innova (Rp 500.000)")
				fmt.Println("SPORT : Porsche (Rp 900.000), BMW (Rp 900.000)")
				fmt.Print("Masukkan nama mobil: ")
				fmt.Scan(&namaMobil)
				if namaMobil == "pajero" || namaMobil == "Pajero" || namaMobil == "PAJERO" ||
					namaMobil == "fortuner" || namaMobil == "Fortuner" || namaMobil == "FORTUNER" {
					hargaPerHari, mobilTersedia = 650000, false
				} else if namaMobil == "avanza" || namaMobil == "Avanza" || namaMobil == "AVANZA" ||
					namaMobil == "innova" || namaMobil == "Innova" || namaMobil == "INNOVA" {
					hargaPerHari, mobilTersedia = 500000, false
				} else if namaMobil == "porsche" || namaMobil == "Porsche" || namaMobil == "PORSCHE" ||
					namaMobil == "bmw" || namaMobil == "Bmw" || namaMobil == "BMW" {
					hargaPerHari, mobilTersedia = 900000, false
				} else {
					fmt.Println("Error: mobil tidak tersedia, silakan pilih ulang.")
					hargaPerHari = 0
				}
			}
			fmt.Print("Lama menyewa (hari): ")
			fmt.Scan(&lamaSewa)
			if lamaSewa <= 0 {
				fmt.Println("Error: lama sewa tidak valid, unit ini dilewati.")
			} else {
				subTotal = float64(lamaSewa * hargaPerHari)
				if lamaSewa > 3 {
					dapatDiskon, diskon = true, subTotal*0.10
				} else {
					dapatDiskon, diskon = false, 0
				}
				subTotal = subTotal - diskon
				grandTotal = grandTotal + subTotal
				fmt.Printf("Dapat Diskon (10%%) : %t\n", dapatDiskon)
				fmt.Printf("Subtotal Mobil ke-%d (%s): Rp %.0f\n", i, namaMobil, subTotal)
			}
		}
		fmt.Printf("\n=== TOTAL KESELURUHAN PELANGGAN: Rp %.0f ===\n", grandTotal)
		inputValid = false
		fmt.Print("Layani pelanggan berikutnya? (y/n): ")
		for !inputValid {
			fmt.Scanf("%c", &ulang)
			if ulang == 'y' || ulang == 'Y' {
				cekUlang, inputValid = true, true
			} else if ulang == 'n' || ulang == 'N' {
				cekUlang, inputValid = false, true
			} else if ulang != '\n' && ulang != '\r' && ulang != ' ' {
				fmt.Println("Error: input tidak valid, masukkan 'y' atau 'n'.")
				fmt.Print("layani pelanggan berikutnya? (y/n): ")
			}
		}
	}
	fmt.Println("===== TERIMA KASIH TELAH MEMESAN MOBIL DI BOJONGSANTOS SEMOGA REJEKI DILANCARKAN =====")
}
