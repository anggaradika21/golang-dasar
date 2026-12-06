
package main

import "fmt"

// 1. Fungsi tanpa pointer
func ubahNilaiBiasa(x int) {
	x = 100
}

// 2. Fungsi menggunakan pointer
func ubahNilaiPointer(x *int) {
	*x = 100
}

func main() {

	fmt.Println("===== BELAJAR POINTER GOLANG =====")

	// 1. Deklarasi variabel
	fmt.Println("\n1. Deklarasi Pointer")

	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	// 2. Mengakses nilai pointer
	fmt.Println("\n2. Mengakses Nilai Pointer")

	fmt.Println("Nilai melalui pointer:", *ptr)

	// 3. Pointer tanpa fungsi
	fmt.Println("\n3. Pointer Tanpa Fungsi")

	nilai := 20
	fmt.Println("Sebelum diubah:", nilai)

	ubahNilaiBiasa(nilai)

	fmt.Println("Sesudah diubah:", nilai)

	// 4. Pointer dengan fungsi
	fmt.Println("\n4. Pointer Dengan Fungsi")

	angka2 := 50
	fmt.Println("Sebelum diubah:", angka2)

	ubahNilaiPointer(&angka2)

	fmt.Println("Sesudah diubah:", angka2)

	// 5. Pointer menggunakan new
	fmt.Println("\n5. Pointer Menggunakan new")

	angka3 := new(int)
	*angka3 = 75

	fmt.Println("Nilai pointer baru:", *angka3)
	fmt.Println("Alamat pointer baru:", angka3)

	fmt.Println("\n===== PROGRAM SELESAI =====")
}
