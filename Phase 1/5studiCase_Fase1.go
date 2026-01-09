package main

import (
	"fmt"
)

func main() {
	saldoDompet := 200000
	totalBelanjaan := 0
	var keranjang []string
	keranjang = append(keranjang, "Sensor Kelembaban", "Sensor Suhu", "Sensor Cahaya")
	fmt.Println("Saldo Dompet:", saldoDompet)
	fmt.Println("Keranjang Belanja:", keranjang)

	hargaBarang := []int{60000, 60000, 60000}
	fmt.Println("Harga Barang:", hargaBarang)

	for index, item := range keranjang {
		harga := hargaBarang[index]
		fmt.Printf("Barang ke-%d: %s, \nHarga: %d\n", index+1, item, harga)
	}

	for _, harga := range hargaBarang {
		totalBelanjaan += harga
	}

	fmt.Println("\nTotal Belanjaan:", totalBelanjaan)

	if saldoDompet >= totalBelanjaan {
		sisaSaldo := saldoDompet - totalBelanjaan
		fmt.Println("✅ Status: Pembayaran Berhasil!")
		fmt.Printf("Sisa Saldo   : Rp %d\n", sisaSaldo)
	} else {
		kekurangan := totalBelanjaan - saldoDompet
		fmt.Println("❌ Status: Pembayaran Gagal!")
		fmt.Printf("Keterangan   : Saldo kurang Rp %d\n", kekurangan)
	}
}
