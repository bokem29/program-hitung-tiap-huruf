package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

func main() {
	// baca file text.txt
	file, err := os.Open("text.txt")
	if err != nil {
		fmt.Printf("Error membuka file: %v\n", err)
		return
	}
	defer file.Close()

	// map untuk menyimpan jumlah kemunculan setiap karakter
	charCount := make(map[rune]int)

	// scanner untuk membaca file baris per baris
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// iterasi setiap karakter dalam baris
		for _, char := range line {
			// konversi ke uppercase untuk huruf
			upperChar := unicode.ToUpper(char)

			// cek apakah karakter adalah huruf A-Z atau angka 0-9
			if (upperChar >= 'A' && upperChar <= 'Z') || (char >= '0' && char <= '9') {
				charCount[upperChar]++
			}
		}
	}

	// cek error saat membaca file
	if err := scanner.Err(); err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		return
	}

	// tampilkan hasil
	fmt.Println("Nama file: text.txt")
	fmt.Println("-------------")
	fmt.Println("Statistik huruf:")
	fmt.Println("-------------")

	// tampilkan huruf A-Z
	for i := 'A'; i <= 'Z'; i++ {
		if count, exists := charCount[i]; exists {
			fmt.Printf("%c: %d\n", i, count)
		}
	}

	// tampilkan angka 0-9
	for i := '0'; i <= '9'; i++ {
		if count, exists := charCount[i]; exists {
			fmt.Printf("%c: %d\n", i, count)
		}
	}

	fmt.Println("-------------")
}
