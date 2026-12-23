package tampilan

import "fmt"

// OpsiMenu adalah satu baris pilihan menu beserta kode yang dikembalikan jika dipilih.
type OpsiMenu struct {
	Label string
	Kode  int
}

// PilihMenu menampilkan menu bernomor dan mengembalikan kode pilihan.
// Pilihan terakhir (labelKeluar) mengembalikan 0.
func PilihMenu(judul string, daftar []OpsiMenu, labelKeluar string) int {
	return PilihMenuInfo(judul, "", daftar, labelKeluar)
}

// PilihMenuInfo sama dengan PilihMenu, dengan satu baris info di bawah judul kotak.
func PilihMenuInfo(judul, info string, daftar []OpsiMenu, labelKeluar string) int {
	var baris []string
	var i, pilihan int

	for i = 0; i < len(daftar); i++ {
		baris = append(baris, fmt.Sprintf("%d. %s", i+1, daftar[i].Label))
	}
	baris = append(baris, fmt.Sprintf("%d. %s", len(daftar)+1, labelKeluar))
	fmt.Println()
	Kotak(judul, info, baris)
	pilihan = BacaRentang("Pilihan Anda: ", 1, len(daftar)+1)
	if pilihan == len(daftar)+1 {
		return 0
	}
	return daftar[pilihan-1].Kode
}
