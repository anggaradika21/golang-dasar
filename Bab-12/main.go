
package main

import "fmt"

// 1. Membuat Struct
type Mahasiswa struct {
	Nama    string
	Umur    int
	Jurusan string
}

// 2. Method sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Println("Halo, nama saya", m.Nama)
	fmt.Println("Umur saya", m.Umur, "tahun")
	fmt.Println("Jurusan saya", m.Jurusan)
}

// 3. Method dengan Return Value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 4. Method dengan Value Receiver
func (m Mahasiswa) UbahNamaSementara(nama string) {
	m.Nama = nama
	fmt.Println("Nama di dalam method:", m.Nama)
}

// 5. Method dengan Pointer Receiver
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

// 6. Method untuk menampilkan data
func (m Mahasiswa) TampilkanData() {
	fmt.Println("Nama:", m.Nama)
	fmt.Println("Umur:", m.Umur)
	fmt.Println("Jurusan:", m.Jurusan)
}

func main() {

	fmt.Println("===== BELAJAR METHOD GOLANG =====")

	// Membuat objek Mahasiswa
	mhs := Mahasiswa{
		Nama:    "Dika",
		Umur:    17,
		Jurusan: "Rekayasa Perangkat Lunak",
	}

	// 1. Method sederhana
	fmt.Println("\n1. METHOD SEDERHANA")
	mhs.Perkenalan()

	// 2. Method dengan Return Value
	fmt.Println("\n2. METHOD DENGAN RETURN VALUE")
	tahunLahir := mhs.TahunLahir(2026)
	fmt.Println("Perkiraan tahun lahir:", tahunLahir)

	// 3. Value Receiver
	fmt.Println("\n3. VALUE RECEIVER")
	fmt.Println("Nama sebelum diubah:", mhs.Nama)

	mhs.UbahNamaSementara("Andi")

	fmt.Println("Nama asli setelah method:", mhs.Nama)

	// 4. Pointer Receiver
	fmt.Println("\n4. POINTER RECEIVER")
	fmt.Println("Nama sebelum diubah:", mhs.Nama)

	mhs.UbahNama("Budi")

	fmt.Println("Nama setelah diubah:", mhs.Nama)

	// 5. Menampilkan seluruh data
	fmt.Println("\n5. MENAMPILKAN DATA MAHASISWA")
	mhs.TampilkanData()

	fmt.Println("\n===== PROGRAM SELESAI =====")
}
