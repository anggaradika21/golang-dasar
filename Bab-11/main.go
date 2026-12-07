
package main

import "fmt"

// 1. Membuat Struct Mahasiswa
type Mahasiswa struct {
	Nama  string
	Umur  int
	Jurusan string
	Aktif bool
}

// 2. Membuat Struct Alamat
type Alamat struct {
	Jalan string
	Kota  string
}

// 3. Struct di dalam Struct
type DataMahasiswa struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

// 4. Fungsi untuk mengubah umur menggunakan Pointer
func ubahUmur(m *Mahasiswa, umurBaru int) {
	m.Umur = umurBaru
}

func main() {

	fmt.Println("===== BELAJAR STRUCT GOLANG =====")

	// 1. Membuat variabel dari Struct
	fmt.Println("\n1. Membuat Struct")

	var mhs1 Mahasiswa

	mhs1.Nama = "Dika"
	mhs1.Umur = 18
	mhs1.Jurusan = "Rekayasa Perangkat Lunak"
	mhs1.Aktif = true

	fmt.Println("Data Mahasiswa 1:")
	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Umur:", mhs1.Umur)
	fmt.Println("Jurusan:", mhs1.Jurusan)
	fmt.Println("Status Aktif:", mhs1.Aktif)

	// 2. Struct Literal
	fmt.Println("\n2. Struct Literal")

	mhs2 := Mahasiswa{
		Nama:    "Andi",
		Umur:    19,
		Jurusan: "Teknik Komputer",
		Aktif:   true,
	}

	fmt.Println("Data Mahasiswa 2:", mhs2)

	// 3. Mengakses Field
	fmt.Println("\n3. Mengakses Field")

	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println("Jurusan:", mhs2.Jurusan)

	// 4. Struct di dalam Struct
	fmt.Println("\n4. Struct di dalam Struct")

	mhs3 := DataMahasiswa{
		Nama: "Budi",
		Umur: 20,
		Alamat: Alamat{
			Jalan: "Jl. Merdeka",
			Kota:  "Subang",
		},
	}

	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Umur:", mhs3.Umur)
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)
	fmt.Println("Kota:", mhs3.Alamat.Kota)

	// 5. Pointer ke Struct
	fmt.Println("\n5. Pointer ke Struct")

	fmt.Println("Umur sebelum diubah:", mhs1.Umur)

	ubahUmur(&mhs1, 21)

	fmt.Println("Umur setelah diubah:", mhs1.Umur)

	fmt.Println("\n===== PROGRAM SELESAI =====")
}
