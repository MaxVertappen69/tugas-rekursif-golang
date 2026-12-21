package main

import "fmt"

func cetakHalo(n int) {
	if n == 0 {
		return
	}

	fmt.Println("Halo")
	cetakHalo(n - 1)
}

func main() {
	cetakHalo(4)
}