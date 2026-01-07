package main

import "fmt"

func main() {
	// looping seperti java/c/php increase
	fmt.Println("\nLooping Java/C/PHP\n===Proses Keranjang Belanja===")
	jumlahBarang := 3

	for i := 1; i <= jumlahBarang; i++ {
		fmt.Println("memproses barang ke-", i, "di keranjang...")
	}

	//looping seperti java/c/php decrease
	fmt.Println("\n\nLooping Java/C/PHP\n===Proses Keranjang Belanja===")
	jmlBarang := 1
	for i := 3; i >= jmlBarang; i-- {
		fmt.Println("memproses barang ke-", i, "di Kelanjang...")
	}

	//looping seperti while increase
	fmt.Println("\n\nLooping while\n===Hitung Waktu Bayar===")
	wktBayar := 0
	for wktBayar <= 3 {
		fmt.Println("Sisa waktu pembayaran", wktBayar)
		wktBayar++
	}

	//looping seperti while decrease
	fmt.Println("\n\nLooping while\n===Hitung Waktu Bayar===")
	waktuBayar := 3
	for waktuBayar >= 0 {
		fmt.Println("Sisa waktu pembayaran", waktuBayar)
		waktuBayar--
	}

	//infinite loop
	//jika setelah for tidak ada kondisi if else atau apapun maka loop dianggap infiniti hingga distop manual
	fmt.Println("\nInfinite Loop")
	infiniteLoop := 0
	for {
		fmt.Println("Infinite Loop ke-", infiniteLoop)
		infiniteLoop++
	}
}
