
package main

import "fmt"

func main() {

	fmt.Println("===== BELAJAR ARRAY, SLICE DAN MAP =====")

	// =================================
	// 1. ARRAY
	// =================================

	fmt.Println("\n1. ARRAY")

	var buah [3]string

	buah[0] = "Apel"
	buah[1] = "Mangga"
	buah[2] = "Jeruk"

	fmt.Println("Daftar buah:", buah)
	fmt.Println("Buah pertama:", buah[0])
	fmt.Println("Jumlah buah:", len(buah))

	// Array dengan nilai langsung
	angka := [5]int{10, 20, 30, 40, 50}

	fmt.Println("Daftar angka:", angka)

	// Menampilkan seluruh isi array
	fmt.Println("Isi array:")
	for index, value := range angka {
		fmt.Println(index, ":", value)
	}

	// =================================
	// 2. SLICE
	// =================================

	fmt.Println("\n2. SLICE")

	warna := []string{"Merah", "Hijau", "Biru"}

	fmt.Println("Daftar warna:", warna)

	// Menambahkan data ke slice
	warna = append(warna, "Kuning")

	fmt.Println("Setelah append:", warna)

	// Mengakses data slice
	fmt.Println("Warna pertama:", warna[0])

	// Menampilkan panjang dan kapasitas
	fmt.Println("Panjang slice:", len(warna))
	fmt.Println("Kapasitas slice:", cap(warna))

	// Membuat slice menggunakan make
	nilai := make([]int, 3)

	nilai[0] = 80
	nilai[1] = 85
	nilai[2] = 90

	fmt.Println("Daftar nilai:", nilai)

	// =================================
	// 3. MAP
	// =================================

	fmt.Println("\n3. MAP")

	// Membuat map
	siswa := map[string]int{
		"Andi": 90,
		"Budi": 85,
		"Citra": 95,
	}

	fmt.Println("Data nilai siswa:", siswa)

	// Mengakses data map
	fmt.Println("Nilai Andi:", siswa["Andi"])

	// Menambahkan data
	siswa["Dika"] = 88

	fmt.Println("Setelah menambahkan data:", siswa)

	// Mengubah data
	siswa["Budi"] = 92

	fmt.Println("Setelah mengubah data:", siswa)

	// Menghapus data
	delete(siswa, "Citra")

	fmt.Println("Setelah menghapus data:", siswa)

	// Menampilkan seluruh isi map
	fmt.Println("Daftar nilai siswa:")

	for nama, nilai := range siswa {
		fmt.Println(nama, ":", nilai)
	}

	// =================================
	// 4. PEMERIKSAAN DATA MAP
	// =================================

	fmt.Println("\n4. PEMERIKSAAN DATA MAP")

	nilaiDika, ditemukan := siswa["Dika"]

	if ditemukan {
		fmt.Println("Nilai Dika:", nilaiDika)
	} else {
		fmt.Println("Data Dika tidak ditemukan")
	}

	fmt.Println("\n===== PROGRAM SELESAI =====")
}
