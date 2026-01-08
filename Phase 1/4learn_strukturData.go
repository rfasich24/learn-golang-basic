package main

import "fmt"

func main() {
	// --- 1. ARRAY ---
	// Array memiliki ukuran yang tetap (Sifat kaku) artinya tidak bisa di append, ketika dideklarasikan 5 value maka akan tetap 5 tidak bisa berkurang maupun bertambah
	var lokerPengiriman [3]string
	lokerPengiriman[0] = "Paket A (Jakarta)"
	lokerPengiriman[1] = "Paket B (Surabaya)"
	lokerPengiriman[2] = "Paket C (Jogja)"
	// jika ditambah lagi maka program akan eror/panic

	fmt.Println("\n===Data Loker Pengiriman===")
	fmt.Println(lokerPengiriman)

	for i := 0; i <= 2; i++ {
		fmt.Println("loker ke-", lokerPengiriman[i])
	}

	// --- 2. SLICE ---
	// Slice memiliki ukuran yang dinamis (Sifat fleksibel) artinya bisa di append, ketika dideklarasikan 3 value maka akan tetap 3 tetapi bisa bertambah maupun berkurang
	// jika ditambah lagi maka program tidak akan eror/panic
	keranjangBelanja := []string{"Baju", "Celana", "Sepatu"}
	fmt.Println("\n===Data Keranjang Belanja===")
	fmt.Println(keranjangBelanja)

	// menambahkan data ke slice dengan append
	keranjangBelanja = append(keranjangBelanja, "Topi")
	fmt.Println("\n===Data Keranjang Belanja Setelah Ditambah===")
	fmt.Println(keranjangBelanja)

	// menghapus data dari slice dengan slicing
	keranjangBelanja = keranjangBelanja[:len(keranjangBelanja)-1]
	fmt.Println("\n===Data Keranjang Belanja Setelah Dihapus===")
	fmt.Println(keranjangBelanja)

	// --- 3. MAP ---
	// Map adalah struktur data yang menyimpan pasangan key-value, dimana setiap key unik dan digunakan untuk mengakses nilai yang terkait.
	// Map memiliki ukuran yang dinamis (Sifat fleksibel) artinya bisa di append, ketika dideklarasikan 3 value maka akan tetap 3 tetapi bisa bertambah maupun berkurang
	// jika ditambah lagi maka program tidak akan eror/panic
	dataPengguna := make(map[string]string)
	dataPengguna["nama"] = "John Doe"
	dataPengguna["email"] = "john.doe@example.com"
	fmt.Println("\n===Data Pengguna===")
	fmt.Println(dataPengguna)
	fmt.Println(dataPengguna["nama"])
	fmt.Println(dataPengguna["email"])

	// menambahkan data ke map dengan assignment
	dataPengguna["alamat"] = "Jl. Merdeka No. 123"
	fmt.Println("\n===Data Pengguna Setelah Ditambah===")
	fmt.Println(dataPengguna)

	// menghapus data dari map dengan delete
	delete(dataPengguna, "email")
	fmt.Println("\n===Data Pengguna Setelah Dihapus===")
	fmt.Println(dataPengguna)

	// --- 4. STRUCT ---
	// Struct adalah tipe data yang digunakan untuk mengelompokkan beberapa nilai yang terkait menjadi satu kesatuan. Struct memungkinkan kita untuk membuat tipe data kustom yang dapat menyimpan berbagai jenis informasi.
	type Produk struct {
		nama  string
		harga int
		stok  int
	}

	produkA := Produk{
		nama:  "Laptop",
		harga: 15000000,
		stok:  10,
	}

	fmt.Println("\n===Data Produk A===")
	fmt.Println("Nama:", produkA.nama)
	fmt.Println("Harga:", produkA.harga)
	fmt.Println("Stok:", produkA.stok)

	produkB := Produk{
		nama:  "Smartphone",
		harga: 5000000,
		stok:  20,
	}

	fmt.Println("\n===Data Produk B===")
	fmt.Println("Nama:", produkB.nama)
	fmt.Println("Harga:", produkB.harga)
	fmt.Println("Stok:", produkB.stok)

	// menambahkan data ke struct dengan assignment
	produkA.stok = 15
	fmt.Println("\n===Data Produk A Setelah Stok Diperbarui===")
	fmt.Println("Nama:", produkA.nama)
	fmt.Println("Harga:", produkA.harga)
	fmt.Println("Stok:", produkA.stok)

	// menghapus data dari struct dengan assignment (tidak bisa dihapus, tetapi bisa diubah nilainya)
	produkB.harga = 4500000
	fmt.Println("\n===Data Produk B Setelah Harga Diperbarui===")
	fmt.Println("Nama:", produkB.nama)
	fmt.Println("Harga:", produkB.harga)
	fmt.Println("Stok:", produkB.stok)

	// --- 5. POINTER ---
	// Pointer adalah variabel yang menyimpan alamat memori dari variabel lain. Pointer memungkinkan kita untuk mengakses dan memodifikasi nilai dari variabel yang berada di alamat memori tertentu.
	var angka int = 10
	var pointerAngka *int = &angka

	fmt.Println("\n===Data Angka===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Alamat Memori Angka:", &angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)
	fmt.Println("Alamat Memori Pointer Angka:", pointerAngka)

	// mengubah nilai melalui pointer
	*pointerAngka = 20
	fmt.Println("\n===Data Angka Setelah Diubah Melalui Pointer===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// mengubah nilai langsung
	angka = 30
	fmt.Println("\n===Data Angka Setelah Diubah Langsung===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// mengubah nilai melalui pointer lagi
	*pointerAngka = 40
	fmt.Println("\n===Data Angka Setelah Diubah Melalui Pointer Lagi===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// mengubah nilai langsung lagi
	angka = 50
	fmt.Println("\n===Data Angka Setelah Diubah Langsung Lagi===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// mengubah nilai melalui pointer lagi
	*pointerAngka = 60
	fmt.Println("\n===Data Angka Setelah Diubah Melalui Pointer Lagi===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// mengubah nilai langsung lagi
	angka = 70
	fmt.Println("\n===Data Angka Setelah Diubah Langsung Lagi===")
	fmt.Println("Nilai Angka:", angka)
	fmt.Println("Nilai Pointer Angka:", *pointerAngka)

	// --- 3. ITERASI (FOR ... RANGE) ---
	// Ini adalah cara paling khas (idiomatic) di Go untuk membaca Array/Slice satu per satu.
	fmt.Println("\n=== Rincian Barang di Keranjang ===")

	// 'index' adalah urutan (dimulai dari 0)
	// 'item' adalah nilai datanya
	for index, item := range keranjangBelanja {
		fmt.Printf("Barang ke-%d: %s\n", index+1, item)
	}
}
