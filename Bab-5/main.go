
package main

import "fmt"

// 1. Konstanta tanpa tipe
const namaAplikasi = "Sistem Informasi Sekolah"
const versiAplikasi = "1.0.0"

// 2. Konstanta dengan tipe
const tahunPembuatan int = 2026
const pajak float64 = 0.10

// 3. Grup konstanta
const (
    hariSenin  = "Senin"
    hariSelasa = "Selasa"
    hariRabu   = "Rabu"
)

// 4. Menggunakan iota
const (
    statusAktif = iota
    statusTidakAktif
    statusPending
)

func main() {
    fmt.Println("===== INFORMASI APLIKASI =====")
    fmt.Println("Nama:", namaAplikasi)
    fmt.Println("Versi:", versiAplikasi)
    fmt.Println("Tahun Pembuatan:", tahunPembuatan)
    fmt.Println("Pajak:", pajak)

    fmt.Println("\n===== GRUP KONSTANTA =====")
    fmt.Println("Hari 1:", hariSenin)
    fmt.Println("Hari 2:", hariSelasa)
    fmt.Println("Hari 3:", hariRabu)

    fmt.Println("\n===== STATUS APLIKASI =====")
    fmt.Println("Aktif:", statusAktif)
    fmt.Println("Tidak Aktif:", statusTidakAktif)
    fmt.Println("Pending:", statusPending)
}
