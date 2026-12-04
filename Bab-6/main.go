
package main

import "fmt"

func main() {
    // 1. Operator Aritmatika
    nilai1 := 80
    nilai2 := 75

    fmt.Println("===== OPERATOR ARITMATIKA =====")
    fmt.Println("Penjumlahan:", nilai1+nilai2)
    fmt.Println("Pengurangan:", nilai1-nilai2)
    fmt.Println("Perkalian:", nilai1*nilai2)
    fmt.Println("Pembagian:", nilai1/nilai2)
    fmt.Println("Modulus:", nilai1%nilai2)

    // 2. Operator Perbandingan
    nilaiA := 85
    nilaiB := 90

    fmt.Println("\n===== OPERATOR PERBANDINGAN =====")
    fmt.Println("Sama dengan:", nilaiA == nilaiB)
    fmt.Println("Tidak sama:", nilaiA != nilaiB)
    fmt.Println("Lebih besar:", nilaiA > nilaiB)
    fmt.Println("Lebih kecil:", nilaiA < nilaiB)
    fmt.Println("Lebih besar/sama:", nilaiA >= nilaiB)
    fmt.Println("Lebih kecil/sama:", nilaiA <= nilaiB)

    // 3. Operator Logika
    sudahMengerjakanTugas := true
    sudahMengikutiUjian := false

    fmt.Println("\n===== OPERATOR LOGIKA =====")
    fmt.Println("AND:", sudahMengerjakanTugas && sudahMengikutiUjian)
    fmt.Println("OR:", sudahMengerjakanTugas || sudahMengikutiUjian)
    fmt.Println("NOT:", !sudahMengerjakanTugas)
}
