
package main

import "fmt"

// 1. Function tanpa parameter dan return
func tampilkanJudul() {
    fmt.Println("================================")
    fmt.Println("     SISTEM INFORMASI AKADEMIK")
    fmt.Println("================================")
}

// 2. Function dengan parameter
func tampilkanIdentitas(nama, kelas, jurusan string) {
    fmt.Println("\n===== IDENTITAS SISWA =====")
    fmt.Println("Nama    :", nama)
    fmt.Println("Kelas   :", kelas)
    fmt.Println("Jurusan :", jurusan)
}

// 3. Function dengan return value
func hitungRataRata(nilai1, nilai2, nilai3 float64) float64 {
    return (nilai1 + nilai2 + nilai3) / 3
}

// 4. Function dengan multiple return value
func hitungNilai(nilai1, nilai2 int) (int, int) {
    jumlah := nilai1 + nilai2
    selisih := nilai1 - nilai2

    return jumlah, selisih
}

// 5. Function dengan named return
func tentukanPredikat(nilai float64) (predikat string) {
    if nilai >= 90 {
        predikat = "A"
    } else if nilai >= 80 {
        predikat = "B"
    } else if nilai >= 70 {
        predikat = "C"
    } else {
        predikat = "D"
    }

    return
}

func main() {

    // Memanggil function tanpa parameter
    tampilkanJudul()

    // Data siswa
    nama := "Dika Anggara"
    kelas := "XII"
    jurusan := "Rekayasa Perangkat Lunak"

    // Memanggil function dengan parameter
    tampilkanIdentitas(nama, kelas, jurusan)

    // Data nilai
    nilai1 := 85.0
    nilai2 := 90.0
    nilai3 := 95.0

    fmt.Println("\n===== HASIL NILAI =====")

    // Memanggil function return value
    rataRata := hitungRataRata(nilai1, nilai2, nilai3)
    fmt.Println("Nilai Rata-rata:", rataRata)

    // Memanggil function multiple return
    jumlah, selisih := hitungNilai(90, 80)

    fmt.Println("Jumlah Nilai:", jumlah)
    fmt.Println("Selisih Nilai:", selisih)

    // Memanggil function named return
    predikat := tentukanPredikat(rataRata)
    fmt.Println("Predikat:", predikat)

    // 6. Function as Value
    fmt.Println("\n===== FUNCTION AS VALUE =====")

    sapa := func(nama string) {
        fmt.Println("Halo,", nama)
        fmt.Println("Selamat belajar Golang!")
    }

    sapa("Dika Anggara")

    fmt.Println("\n================================")
    fmt.Println("       PROGRAM SELESAI")
    fmt.Println("================================")
}
