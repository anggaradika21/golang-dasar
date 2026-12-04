
package main

import "fmt"

func main() {

    // DATA SISWA
    nama := "Dika Anggara"
    kelas := "XII RPL"
    nilai := 85

    fmt.Println("================================")
    fmt.Println("       SISTEM PENILAIAN SISWA")
    fmt.Println("================================")
    fmt.Println("Nama  :", nama)
    fmt.Println("Kelas :", kelas)
    fmt.Println("Nilai :", nilai)

    // 1. IF, ELSE IF, ELSE
    fmt.Println("\n===== HASIL PENILAIAN =====")

    if nilai >= 90 {
        fmt.Println("Predikat: A")
    } else if nilai >= 80 {
        fmt.Println("Predikat: B")
    } else if nilai >= 70 {
        fmt.Println("Predikat: C")
    } else {
        fmt.Println("Predikat: D")
    }

    // 2. SWITCH
    hari := "Senin"

    fmt.Println("\n===== JADWAL SEKOLAH =====")

    switch hari {
    case "Senin":
        fmt.Println("Upacara dan pembelajaran")
    case "Selasa":
        fmt.Println("Pembelajaran")
    case "Rabu":
        fmt.Println("Pembelajaran")
    case "Kamis":
        fmt.Println("Pembelajaran")
    case "Jumat":
        fmt.Println("Kegiatan Jumat")
    case "Sabtu", "Minggu":
        fmt.Println("Libur sekolah")
    default:
        fmt.Println("Hari tidak valid")
    }

    // 3. FOR STANDAR
    fmt.Println("\n===== PERULANGAN FOR =====")

    for i := 1; i <= 5; i++ {
        fmt.Println("Pertemuan ke-", i)
    }

    // 4. FOR TANPA KONDISI
    fmt.Println("\n===== FOR TANPA KONDISI =====")

    hitung := 1

    for {
        fmt.Println("Pengulangan:", hitung)
        hitung++

        if hitung > 3 {
            break
        }
    }

    // 5. FOR RANGE
    fmt.Println("\n===== DAFTAR MATA PELAJARAN =====")

    mataPelajaran := []string{
        "Matematika",
        "Bahasa Indonesia",
        "Pemrograman",
        "Bahasa Inggris",
        "Basis Data",
    }

    for index, pelajaran := range mataPelajaran {
        fmt.Println(index+1, pelajaran)
    }

    fmt.Println("\n================================")
    fmt.Println("       PROGRAM SELESAI")
    fmt.Println("================================")
}
