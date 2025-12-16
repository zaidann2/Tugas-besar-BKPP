package main

import "fmt"

func main() {

	fmt.Println("Ketik True untuk menjalankan program")
	var run bool
	fmt.Scanln(&run)
	if run == true {
		for {
			fmt.Println("====== VENDING MACHINE - SET POKEMON ======")
			fmt.Println("1. Mini Set Pokemon      - Rp100000")
			fmt.Println("2. Starter Deck Pokemon  - Rp200000")
			fmt.Println("3. Elite Trainer Pack    - Rp350000")
			fmt.Println("4. Premium Collector Box - Rp500000")
			fmt.Println("5. Keluar")

			var pilih int

			fmt.Print("\nMasukkan nomor barang: ")
			fmt.Scan(&pilih)

			var nama string
			var harga int

			if pilih == 1 {
				nama = "Mini Set Pokemon"
				harga = 100000
			} else if pilih == 2 {
				nama = "Starter Deck Pokemon"
				harga = 200000
			} else if pilih == 3 {
				nama = "Elite Trainer Pack"
				harga = 350000
			} else if pilih == 4 {
				nama = "Premium Collector Box"
				harga = 500000
			} else if pilih == 5 {
				fmt.Println("\nProgram selesai. Terima kasih!")
				run = false
				continue
			} else {
				fmt.Println("Nomor barang tidak tersedia! Coba lagi.\n")
				continue
			}

			var pajak float64 = 0.12
			var hargaFloat float64 = float64(harga)
			hargaSetelahPajak := hargaFloat + (hargaFloat * pajak)

			fmt.Printf("Harga sebelum pajak: Rp %d\n", harga)
			fmt.Printf("Harga setelah pajak (12%%): Rp %.0f\n", hargaSetelahPajak)

			var uang int
			fmt.Print("Masukkan uang (Rp): ")
			fmt.Scan(&uang)

			if uang < int(hargaSetelahPajak) {
				fmt.Println("Uang tidak mencukupi. Transaksi dibatalkan.\n")
				continue
			}

			kembalian := uang - int(hargaSetelahPajak)

			fmt.Println("\n===== STRUK PEMBELIAN =====")
			fmt.Println("Barang   :", nama)
			fmt.Println("Harga    :", int(hargaSetelahPajak))
			fmt.Println("Bayar    :", uang)
			fmt.Println("Kembalian:", kembalian)
			fmt.Println("====================================\n")
		}
	}
}
