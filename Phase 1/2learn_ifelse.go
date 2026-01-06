package main

import "fmt"

func main() {
	// Looping dengan for
	fmt.Println("===Sistem Pengecekan Checkout===")
	stokBarang := 10
	permintaanBeli := 20

	// DISEKITAR KONDISI TIDAK PERLU KURUNG
	if permintaanBeli <= stokBarang {
		fmt.Println("Pembelian berhasil!")
		stokBarang -= permintaanBeli
		fmt.Println("Sisa stok:", stokBarang)
	} else if stokBarang > 0 {
		fmt.Println("⚠️ Transaksi gagal: Stok tidak mencukupi. Sisa stok hanya:", stokBarang)
	} else {
		fmt.Println("❌ Transaksi gagal: Barang habis (Out of Stock).")
	}
}
