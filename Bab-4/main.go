
package main

import "fmt"

func main() {
    // 1. Menggunakan keyword var
    var nama string = "Dika Anggara"
    var umur int = 18
    var sekolah string = "SMKN 2 Subang"

    // 2. Menggunakan Type Inference
    var jurusan = "Rekayasa Perangkat Lunak"
    var kelas = "XII"

    // 3. Menggunakan Short Declaration
    alamat := "Subang, Jawa Barat"
    hobi := "Hiking"

    // 4. Multiple Declaration
    var nilai1, nilai2, nilai3 int = 85, 90, 95

    // 5. Mengganti nilai variabel
    umur = 19

    // 6. Menampilkan data
    fmt.Println("===== DATA SISWA =====")
    fmt.Println("Nama:", nama)
    fmt.Println("Umur:", umur)
    fmt.Println("Sekolah:", sekolah)
    fmt.Println("Jurusan:", jurusan)
    fmt.Println("Kelas:", kelas)
    fmt.Println("Alamat:", alamat)
    fmt.Println("Hobi:", hobi)

    fmt.Println("\n===== NILAI =====")
    fmt.Println("Nilai 1:", nilai1)
    fmt.Println("Nilai 2:", nilai2)
    fmt.Println("Nilai 3:", nilai3)
}