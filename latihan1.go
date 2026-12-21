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

func main() {
	fmt.Println("=== Latihan 1: cetakHalo(4) ===")
	cetakHalo(4)

	fmt.Println("\n=== Latihan 2: jumlah(5) ===")
	fmt.Println("Hasil:", jumlah(5))
}