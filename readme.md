# 🔠 Character Counter from File (Golang)

Program ini dibuat untuk **menghitung jumlah kemunculan setiap huruf (A–Z)** dan **angka (0–9)** dari sebuah file teks bernama `text.txt`.  
Hasilnya akan ditampilkan langsung di terminal.

---

## 📁 Deskripsi Program

Program akan:
1. Membuka file `text.txt`.
2. Membaca isi file baris demi baris.
3. Mengubah semua huruf menjadi **uppercase** agar perhitungan tidak membedakan huruf besar dan kecil.
4. Menghitung frekuensi setiap huruf (`A-Z`) dan angka (`0-9`).
5. Menampilkan hasil statistik ke layar.

---

## ⚙️ Cara Menjalankan

### 1. Siapkan file input
Buat file bernama `text.txt` di direktori yang sama dengan file program Go.  
Isi file contoh:

BYANTARA2901
EVANM1O
RAIHAN03

### 2. Jalankan program

```bash
go run main.go
```


```yaml
Nama file: text.txt
-------------
Statistik huruf:
-------------
A: 5
B: 1
E: 1
H: 1
I: 1
M: 1
N: 3
O: 1
R: 2
T: 1
Y: 1
0: 2
1: 2
2: 1
3: 1
-------------
```

## 🧩 Struktur Proyek

```
.
├── main.go        # Kode program utama
└── text.txt       # File input teks
```

## 🧠 Penjelasan Singkat Kode

- bufio.NewScanner(file) → Membaca file baris demi baris.

- unicode.ToUpper(char) → Mengubah huruf kecil menjadi huruf besar.

- charCount[upperChar]++ → Menambahkan hitungan untuk setiap karakter.

- Loop terpisah digunakan untuk menampilkan huruf (A-Z) dan angka (0-9).


## 💡 Catatan

- Program hanya menghitung huruf alfabet (A–Z) dan angka (0–9).

- Simbol dan tanda baca akan diabaikan.

- Pastikan file text.txt berada di direktori yang sama dengan main.go.