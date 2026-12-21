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

func main() {
	fmt.Println("=== Latihan 1: cetakHalo(4) ===")
	cetakHalo(4)
}