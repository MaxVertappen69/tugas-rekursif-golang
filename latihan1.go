package main

import "fmt"

// Latihan 1: Mencetak "Halo" sebanyak n kali
func cetakHalo(n int) {
	if n == 0 {
		return
	}
	fmt.Println("Halo")
	cetakHalo(n - 1)
}

// Latihan 2: Penjumlahan berurutan 1 + 2 + ... + n
func jumlah(n int) int {
	if n <= 1 {
		return n
	}
	return n + jumlah(n-1)
}

// Latihan 3: Menghitung banyak digit bilangan bulat positif
func hitungDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + hitungDigit(n/10)
}

func main() {
	fmt.Println("=== Latihan 1: cetakHalo(4) ===")
	cetakHalo(4)

	fmt.Println("\n=== Latihan 2: jumlah(5) ===")
	fmt.Println("Hasil:", jumlah(5))

	fmt.Println("\n=== Latihan 3: hitungDigit(1234) ===")
	fmt.Println("Jumlah digit:", hitungDigit(1234))
}