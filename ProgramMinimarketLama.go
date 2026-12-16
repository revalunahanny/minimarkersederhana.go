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
			var totalBelanja float64 = 0.0
			var statusMember bool = false

			for {
				fmt.Print("Apakah pelanggan memiliki kartu member? (y/n): ")
				var inputMember string
				_, errMember := fmt.Scanln(&inputMember)
				if errMember != nil || len(inputMember) != 1 {
					var discard string
					fmt.Scanln(&discard)
					fmt.Println("[Peringatan] Input tidak valid. Masukkan huruf 'y' atau 'n'.")
					continue
				}

				konfirmasiMember := inputMember[0]
				if konfirmasiMember == 'y' || konfirmasiMember == 'Y' {
					statusMember = true
					break
				} else if konfirmasiMember == 'n' || konfirmasiMember == 'N' {
					statusMember = false
					break
				}
				fmt.Println("[Peringatan] Input tidak valid. Masukkan huruf 'y' atau 'n'.")
			}

			fmt.Println("\n--- Input Daftar Belanja Barang ---")
			fmt.Println("Ketik 'selesai' pada nama barang untuk mengakhiri input.")

			for {
				fmt.Print("\nMasukkan nama barang (gunakan '-' atau '_' jika berspasi): ")
				var namaBarang string
				_, errBarang := fmt.Scanln(&namaBarang)
				if errBarang != nil || namaBarang == "" {
					var discard string
					fmt.Scanln(&discard)
					fmt.Println("[Peringatan] Nama barang tidak boleh kosong.")
					continue
				}

				if namaBarang == "selesai" || namaBarang == "SELESAI" || namaBarang == "Selesai" {
					break
				}

				var hargaSatuan float64 = 0.0
				for {
					fmt.Print("Masukkan harga satuan (Rp): ")
					_, errHarga := fmt.Scanln(&hargaSatuan)

					if errHarga != nil || hargaSatuan <= 0 {
						var discard string
						fmt.Scanln(&discard)
						fmt.Println("[Peringatan] Harga harus berupa angka positif (> 0). Coba lagi.")
					} else {
						break
					}
				}

				var jumlahBeli int = 0
				for {
					fmt.Print("Masukkan jumlah beli: ")
					_, errJumlah := fmt.Scanln(&jumlahBeli)

					if errJumlah != nil || jumlahBeli <= 0 {
						var discard string
						fmt.Scanln(&discard)
						fmt.Println("[Peringatan] Jumlah beli harus berupa angka bulat positif (> 0). Coba lagi.")
					} else {
						break
					}
				}

				subtotalBarang := float64(jumlahBeli) * hargaSatuan
				totalBelanja += subtotalBarang
				fmt.Printf("[Sukses] %s (%d x Rp %.2f) ditambahkan. Subtotal: Rp %.2f\n", namaBarang, jumlahBeli, hargaSatuan, subtotalBarang)
			}

			if totalBelanja == 0 {
				fmt.Println("[Info] Transaksi dibatalkan karena keranjang kosong.")
				continue
			}

			fmt.Printf("[Info] Status member: %t | Total belanja sementara: Rp %.2f\n", statusMember, totalBelanja)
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
