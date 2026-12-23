// Package tampilan berisi semua yang berhubungan dengan terminal: kotak menu, judul, tabel, warna, dan input.
package tampilan

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// lebarLayar adalah lebar semua kotak dan judul, dihitung dalam kolom terminal.
const lebarLayar int = 60

const (
	warnaHijau = "\x1b[32m"
	warnaMerah = "\x1b[31m"
	warnaReset = "\x1b[0m"
)

// lebarRune mengembalikan jumlah kolom terminal yang dipakai satu karakter:
// emoji memakai 2 kolom, penanda variasi emoji (U+FE0F) dan penyambung (U+200D) tidak memakai kolom.
func lebarRune(r rune) int {
	switch {
	case r == 0xFE0F || r == 0x200D:
		return 0
	case r >= 0x1F300 || r == 0x274C:
		return 2
	}
	return 1
}

// lebarTampil menghitung lebar teks di layar dengan mengabaikan kode warna ANSI.
func lebarTampil(s string) int {
	var n int
	var dalamKode bool
	var r rune

	for _, r = range s {
		if dalamKode {
			if r == 'm' {
				dalamKode = false
			}
		} else if r == '\x1b' {
			dalamKode = true
		} else {
			n += lebarRune(r)
		}
	}
	return n
}

func spasi(n int) string {
	if n < 0 {
		n = 0
	}
	return strings.Repeat(" ", n)
}

func garis() {
	fmt.Println(strings.Repeat("=", lebarLayar))
}

func barisKotak(teks string) { // ? Satu baris di dalam kotak, rata kiri
	fmt.Println("| " + teks + spasi(lebarLayar-4-lebarTampil(teks)) + " |")
}

func barisTengah(teks string) { // ? Satu baris di dalam kotak, rata tengah
	var sisa int

	sisa = lebarLayar - 4 - lebarTampil(teks)
	fmt.Println("| " + spasi(sisa/2) + teks + spasi(sisa-sisa/2) + " |")
}

// Kotak menampilkan kotak berjudul. info (boleh kosong) tampil di bawah judul.
func Kotak(judul, info string, baris []string) { // ? Procedure kotak menu standar
	var i int

	garis()
	barisTengah(warnaHijau + "AVICENNA HOSPITAL" + warnaReset)
	barisTengah(judul)
	if info != "" {
		barisTengah(info)
	}
	garis()
	for i = 0; i < len(baris); i++ {
		barisKotak(baris[i])
	}
	garis()
}

// Judul menampilkan judul bagian: ====== teks ======, rata tengah selebar layar.
func Judul(teks string) { // ? Procedure judul bagian
	var isi string
	var sisa int

	isi = " " + teks + " "
	sisa = lebarLayar - lebarTampil(isi)
	fmt.Println(strings.Repeat("=", sisa/2) + isi + strings.Repeat("=", sisa-sisa/2))
}

// GarisTabel menampilkan garis pemisah tabel sepanjang n karakter.
func GarisTabel(n int) {
	fmt.Println(strings.Repeat("-", n))
}

func Sukses(pesan string) { // ? Pesan berhasil berwarna hijau
	fmt.Println(warnaHijau + pesan + warnaReset)
}

func Gagal(pesan string) { // ? Pesan gagal berwarna merah
	fmt.Println(warnaMerah + pesan + warnaReset)
}

// Potong memendekkan teks menjadi paling banyak n karakter agar kolom tabel tidak bergeser.
func Potong(teks string, n int) string {
	var huruf []rune

	if utf8.RuneCountInString(teks) <= n {
		return teks
	}
	huruf = []rune(teks)
	return string(huruf[:n-2]) + ".."
}

// Bungkus memecah teks panjang menjadi beberapa baris selebar lebar karakter.
func Bungkus(teks string, lebar int) []string {
	var hasil []string
	var kata []string
	var baris string
	var i int

	kata = strings.Fields(teks)
	for i = 0; i < len(kata); i++ {
		if baris == "" {
			baris = kata[i]
		} else if utf8.RuneCountInString(baris)+1+utf8.RuneCountInString(kata[i]) <= lebar {
			baris += " " + kata[i]
		} else {
			hasil = append(hasil, baris)
			baris = kata[i]
		}
	}
	if baris != "" {
		hasil = append(hasil, baris)
	}
	return hasil
}

// Sambutan menampilkan layar pembuka aplikasi.
func Sambutan() {
	garis()
	barisTengah(warnaHijau + "SELAMAT DATANG" + warnaReset)
	barisTengah(warnaHijau + "AVICENNA HOSPITAL" + warnaReset)
	garis()
	barisTengah("Keisha Hernantya Zahra 103052330063")
	barisTengah("Muhammad Umar 103052330102")
	barisTengah("DS-47-03")
	garis()
}

func Loading() {
	Cls()
	fmt.Print("Loading")
	Jeda(1)
	fmt.Print(".")
	Jeda(1)
	fmt.Print(".")
	Jeda(1)
	fmt.Print(".")
	Cls()
}

func Cls() { // ? Procedure menghapus atau clear terminal dengan package os
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}
}

func Jeda(detik int) { // ? Procedure untuk jeda waktu
	time.Sleep(time.Duration(detik) * time.Second)
}

func Keluar() { // ? Procedure mengakhiri program dengan pesan penutup
	Cls()
	fmt.Println(warnaHijau + "=======KEPUASAN ANDA ADALAH PRIORITAS KAMI=======" + warnaReset)
	os.Exit(0)
}
