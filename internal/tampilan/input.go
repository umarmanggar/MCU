package tampilan

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/umarmanggar/MCU/internal/model"
)

// Semua input dibaca per baris lewat satu reader agar nama boleh mengandung spasi
// dan input yang salah (misalnya huruf pada isian angka) diminta ulang, tidak membuat program macet.
var masukan = bufio.NewReader(os.Stdin)

func BacaBaris(label string) string { //?Function membaca satu baris teks
	var teks string
	var err error

	fmt.Print(label)
	teks, err = masukan.ReadString('\n')
	if err != nil && teks == "" {
		fmt.Println()
		Keluar()
	}
	return strings.TrimSpace(teks)
}

func BacaTeks(label string) string { //?Function membaca teks yang tidak boleh kosong
	var teks string

	teks = BacaBaris(label)
	for teks == "" {
		fmt.Println("\x1b[31mTidak boleh kosong\x1b[0m")
		teks = BacaBaris(label)
	}
	return teks
}

func BacaAngka(label string) int { //?Function membaca bilangan bulat
	var angka int
	var err error

	angka, err = strconv.Atoi(BacaBaris(label))
	for err != nil {
		fmt.Println("\x1b[31mMasukkan angka yang valid\x1b[0m")
		angka, err = strconv.Atoi(BacaBaris(label))
	}
	return angka
}

func BacaRentang(label string, bawah, atas int) int { //?Function membaca bilangan bulat dalam rentang tertentu
	var angka int

	angka = BacaAngka(label)
	for angka < bawah || angka > atas {
		fmt.Printf("\x1b[31mMasukkan angka antara %d dan %d\x1b[0m\n", bawah, atas)
		angka = BacaAngka(label)
	}
	return angka
}

func BacaTanggal(label string) model.Tanggal { //?Function membaca tanggal format yyyy mm dd
	var t model.Tanggal
	var n int
	var err error
	var valid bool

	valid = false
	for !valid {
		n, err = fmt.Sscan(BacaBaris(label), &t.Tahun, &t.Bulan, &t.Tanggal)
		valid = err == nil && n == 3 && model.TanggalValid(t)
		if !valid {
			fmt.Println("\x1b[31mTanggal tidak valid. Contoh: 2026 12 23\x1b[0m")
		}
	}
	return t
}

func Konfirmasi(pertanyaan string) bool { //?Function konfirmasi ya/tidak
	var jawab string

	jawab = strings.ToLower(BacaBaris(pertanyaan + " (y/n): "))
	for jawab != "y" && jawab != "n" {
		jawab = strings.ToLower(BacaBaris("Ketik y atau n: "))
	}
	return jawab == "y"
}

// BacaPassword membaca password dan menampilkan * untuk setiap karakter yang diketik.
// Backspace menghapus karakter terakhir; Ctrl+C atau Ctrl+D keluar dari aplikasi.
// Jika input bukan terminal (misalnya dialirkan dari file), dipakai pembacaan baris biasa.
func BacaPassword(label string) string {
	var fd int
	var keadaan *term.State
	var err error
	var sandi []byte
	var b, lanjutan [1]byte
	var terakhir rune
	var ukuran int

	fd = int(os.Stdin.Fd())
	if !term.IsTerminal(fd) || masukan.Buffered() > 0 {
		return BacaBaris(label)
	}
	fmt.Print(label)
	keadaan, err = term.MakeRaw(fd)
	if err != nil {
		return BacaBaris("")
	}
	for {
		if n, e := os.Stdin.Read(b[:]); n == 0 || e != nil {
			term.Restore(fd, keadaan)
			fmt.Println()
			Keluar()
		}
		switch {
		case b[0] == '\r' || b[0] == '\n':
			term.Restore(fd, keadaan)
			fmt.Println()
			return string(sandi)
		case b[0] == 3 || b[0] == 4: // Ctrl+C / Ctrl+D
			term.Restore(fd, keadaan)
			fmt.Println()
			Keluar()
		case b[0] == 127 || b[0] == 8: // Backspace
			if len(sandi) > 0 {
				terakhir, ukuran = utf8.DecodeLastRune(sandi)
				_ = terakhir
				sandi = sandi[:len(sandi)-ukuran]
				fmt.Print("\b \b")
			}
		case b[0] == 27: // tombol panah dan sejenisnya dikirim sebagai ESC [ ... : abaikan
			os.Stdin.Read(lanjutan[:])
			if lanjutan[0] == '[' {
				for {
					if n, e := os.Stdin.Read(lanjutan[:]); n == 0 || e != nil || (lanjutan[0] >= 0x40 && lanjutan[0] <= 0x7e) {
						break
					}
				}
			}
		case b[0] >= 32:
			sandi = append(sandi, b[0])
			if b[0]&0xC0 != 0x80 { // satu * per karakter, bukan per byte
				fmt.Print("*")
			}
		}
	}
}
