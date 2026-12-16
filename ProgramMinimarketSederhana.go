package main

import "fmt"

func main() {
	var member, barang string
	var jumlah int
	var harga, total, bayar float64
	var isMember bool
	var kodeMember byte

	for kodeMember != 'y' && kodeMember != 'n' {
		fmt.Print("Member (y/n): ")
		fmt.Scan(&member)
		if len(member) == 1 {
			kodeMember = member[0]
		}
	}
	isMember = (kodeMember == 'y')

	for barang != "selesai" {
		fmt.Print("\nBarang ('selesai' = bayar): ")
		fmt.Scan(&barang)
		if barang != "selesai" {
			fmt.Print("Harga & Jumlah: ")
			fmt.Scan(&harga, &jumlah)
			if harga > 0 && jumlah > 0 {
				total += harga * float64(jumlah)
			} else {
				fmt.Println("Error: Harga & jumlah harus > 0!")
			}
		}
	}

	if isMember && total >= 50000 {
		total = total * 0.90 // Diskon member 10%
	}
	fmt.Printf("\nMember: %c | Total Bayar: Rp %.0f\n", kodeMember, total)

	bayar = -1
	for bayar < total {
		fmt.Print("Uang Tunai (Rp): ")
		fmt.Scan(&bayar)
	}
	fmt.Printf("Kembalian: Rp %.0f | Selesai!\n", bayar-total)
}
