# 🧮 Kalkulator FPB & Analisis Algoritma (Go Web App)

![Go Version](https://img.shields.io/badge/Go-1.20%2B-00ADD8?style=for-the-badge&logo=go)
![HTML5](https://img.shields.io/badge/HTML5-E34F26?style=for-the-badge&logo=html5&logoColor=white)
![CSS3](https://img.shields.io/badge/CSS3-1572B6?style=for-the-badge&logo=css3&logoColor=white)

Aplikasi berbasis web sederhana untuk menghitung **Faktor Persekutuan Terbesar (FPB)** atau *Greatest Common Divisor (GCD)* dari dua bilangan.

Project ini dibuat untuk memenuhi **Tugas Besar** mata kuliah Struktur Data & Algoritma, dengan fokus membandingkan performa antara **Algoritma Iteratif** dan **Algoritma Rekursif**.

---

## ✨ Fitur Utama

* **⚡ High-Performance Computing**: Backend ditulis menggunakan **Go (Golang)** untuk eksekusi perhitungan matematika super cepat.
* **⏱️ Real-time Benchmarking**: Mengukur waktu eksekusi (*Running Time*) hingga satuan nanodetik (presisi tinggi).
* **📊 Analisis Perbandingan**: Membandingkan kecepatan metode Iteratif (Loop) vs Rekursif secara langsung.
* **🎨 Modern UI**: Antarmuka web yang responsif dengan animasi background *Blue Ocean* dan desain *Glassmorphism*.
* **🔄 Logic Stress Test**: Melakukan jutaan kali perulangan di background untuk mendapatkan data waktu yang akurat (menghindari hasil 0 detik).

---

## 🛠️ Teknologi yang Digunakan

* **Backend**: Go (Golang) - `net/http`, `html/template`
* **Frontend**: HTML5, CSS3 (Flexbox, Grid, Keyframe Animations)
* **Tools**: VS Code, Git, Git Bash

---

## 🚀 Cara Menjalankan (Instalasi)

Pastikan kamu sudah menginstall **Go** di komputer kamu.

1.  **Clone Repository ini**
    ```bash
    git clone [https://github.com/Rayhan141205/kalkulator-fpb-go.git](https://github.com/Rayhan141205/kalkulator-fpb-go.git)
    cd kalkulator-fpb-go
    ```

2.  **Jalankan Server**
    Buka terminal di dalam folder project, lalu ketik:
    ```bash
    go run main.go
    ```

3.  **Buka Aplikasi**
    Buka browser (Chrome/Edge) dan akses alamat:
    ```
    http://localhost:8080
    ```

---

## 📂 Struktur Project

```text
kalkulator-fpb-go/
├── main.go               # Logic Backend (Algoritma & Server)
├── templates/
│   └── index.html        # Tampilan Depan (Frontend HTML)
├── static/
│   └── style.css         # Desain & Animasi (CSS)
└── README.md             # Dokumentasi Project 


---

## 📝 Analisis Algoritma

Dalam project ini, kami membandingkan dua pendekatan:

1.  **Iteratif (Euclidean Algorithm)**
    * Menggunakan perulangan `for`.
    * **Space Complexity**: O(1) - Lebih hemat memori.
    * **Kelebihan**: Efisien untuk angka sangat besar karena tidak membebani *Call Stack*.

2.  **Rekursif**
    * Menggunakan pemanggilan fungsi diri sendiri.
    * **Space Complexity**: O(log n) - Menggunakan memori *stack*.
    * **Kelebihan**: Kode lebih singkat dan mudah dibaca untuk logika matematika.

**Hasil Benchmarking:**
Aplikasi ini membuktikan bahwa pada angka kecil, Rekursif bisa sedikit lebih cepat karena optimasi CPU cache, namun pada angka yang sangat besar, Iteratif cenderung lebih stabil dan aman dari *Stack Overflow*.

---

## 👤 Author

**Muhammad Rayhan Pratama**
* NIM: 103012430025
* Universitas Telkom

**Samuel Eka Mulya**
* NIM: 103012400021
* Universitas Telkom
---

*Dibuat dengan ❤️ menggunakan Golang.*