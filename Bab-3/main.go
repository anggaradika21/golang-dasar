
package main

import "fmt"

func main() {
    // 1. Tipe Data String
    var nama string = "Dika Anggara"
    var alamat string = "Subang, Jawa Barat"
    var sekolah string = "SMKN 2 Subang"
    var jurusan string = "Rekayasa Perangkat Lunak"
    var kelas string = "XII"

    // 2. Tipe Data Integer
    var umur int = 18
    var tahunLahir int = 2008
    var jumlahSaudara int = 1
    var nilai int = 90

    // 3. Tipe Data Float
    var tinggi float32 = 170.5
    var berat float64 = 60.5

    // 4. Tipe Data Boolean
    var masihSekolah bool = true
    var sudahLulus bool = false

    // 5. Type Inference
    hobi := "Coding"
    citaCita := "Programmer"
    negara := "Indonesia"

    // 6. Zero Value
    var nomorAbsen int
    var catatan string
    var aktif bool

    // 7. Konversi Tipe Data
    var angka int = 100
    var angkaDesimal float64 = float64(angka)

    // Menampilkan Data
    fmt.Println("===== DATA DIRI =====")
    fmt.Println("Nama:", nama)
    fmt.Println("Alamat:", alamat)
    fmt.Println("Sekolah:", sekolah)
    fmt.Println("Jurusan:", jurusan)
    fmt.Println("Kelas:", kelas)

    fmt.Println("\n===== DATA TAMBAHAN =====")
    fmt.Println("Umur:", umur)
    fmt.Println("Tahun Lahir:", tahunLahir)
    fmt.Println("Jumlah Saudara:", jumlahSaudara)
    fmt.Println("Nilai:", nilai)
    fmt.Println("Tinggi Badan:", tinggi)
    fmt.Println("Berat Badan:", berat)

    fmt.Println("\n===== STATUS =====")
    fmt.Println("Masih Sekolah:", masihSekolah)
    fmt.Println("Sudah Lulus:", sudahLulus)

    fmt.Println("\n===== TYPE INFERENCE =====")
    fmt.Println("Hobi:", hobi)
    fmt.Println("Cita-cita:", citaCita)
    fmt.Println("Negara:", negara)

    fmt.Println("\n===== ZERO VALUE =====")
    fmt.Println("Nomor Absen:", nomorAbsen)
    fmt.Println("Catatan:", catatan)
    fmt.Println("Aktif:", aktif)

    fmt.Println("\n===== KONVERSI TIPE DATA =====")
    fmt.Println("Angka Integer:", angka)
    fmt.Println("Angka Float:", angkaDesimal)
}
