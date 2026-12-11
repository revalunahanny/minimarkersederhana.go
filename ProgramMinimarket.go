package main

import "fmt"

func main() {

	var totalPendapatanHarian float64 = 0.0
	var jumlahTransaksiBerhasil int = 0

menuLoop:
	for {
		fmt.Println("\n========================================")
		fmt.Println("  APLIKASI KASIR MINIMARKET SEDERHANA   ")
		fmt.Println("========================================")
		fmt.Println("1. Mulai Transaksi Baru")
		fmt.Println("2. Keluar & Lihat Rekapitulasi Harian")
		fmt.Print("Pilih menu (1/2): ")

		var inputMenu string
		_, errMenu := fmt.Scanln(&inputMenu)
		if errMenu != nil {
			var discard string
			fmt.Scanln(&discard)
			fmt.Println("[Peringatan] Pilihan menu tidak valid. Silakan ketik angka 1 atau 2.")
			continue
		}

		if inputMenu == "1" {
			fmt.Println("[Info] Fitur transaksi baru sedang diproses...")
		} else if inputMenu == "2" {
			fmt.Println("\n========================================")
			fmt.Println("          REKAPITULASI HARIAN           ")
			fmt.Println("========================================")
			fmt.Printf("Total Transaksi Berhasil : %d\n", jumlahTransaksiBerhasil)
			fmt.Printf("Total Pendapatan Harian  : Rp %.2f\n", totalPendapatanHarian)
			fmt.Println("Terima kasih telah menggunakan aplikasi.")
			break menuLoop
		} else {
			fmt.Println("[Peringatan] Pilihan menu tidak valid. Silakan ketik angka 1 atau 2.")
		}
	}
}
