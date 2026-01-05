package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	// Deklarasi variable dan tipe data
	var namaProduk string = "Sistem Penyiram Otomatis"
	var kategori string = "alat Iot Agro"
	var stok int = 50

	// Deklarasi variable menggunakan ':=' artinya dia akan menebak tipe datanya tanpa kita masukkan tipe data
	hargaSatuan := 850000.00
	isTersedia := true

	// Menampilkan informasi produk
	fmt.Println("===Informasi Produk===")
	fmt.Println("Nama Produk:", namaProduk)
	fmt.Println("Kategori:", kategori)
	fmt.Println("Sisa Stok:", stok, "unit")
	fmt.Println("Harga Satuan: Rp.", hargaSatuan)
	fmt.Println("Status:", isTersedia)
}
