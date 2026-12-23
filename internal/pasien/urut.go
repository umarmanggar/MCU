package pasien

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kunci pengurutan.
const (
	kunciNama    int = 1
	kunciTanggal int = 2
	kunciBiaya   int = 3
	kunciID      int = 4
)

func urutSebelum(x, y model.Pasien, kunci int, naik bool) bool { //?Function true jika x harus berada sebelum y; data kosong selalu di belakang
	var selisih int

	if x.Ada != y.Ada {
		return x.Ada
	}
	if !x.Ada {
		return false
	}
	switch kunci {
	case kunciNama:
		selisih = strings.Compare(strings.ToLower(x.Nama), strings.ToLower(y.Nama))
	case kunciTanggal:
		selisih = model.NilaiTanggal(x.Waktu) - model.NilaiTanggal(y.Waktu)
	case kunciBiaya:
		selisih = x.Biaya - y.Biaya
	default:
		selisih = x.ID - y.ID
	}
	if naik {
		return selisih < 0
	}
	return selisih > 0
}

func selectionSort(rs *model.Data, kunci int, naik bool) { //?Selection Sort
	var pass, i, terpilih int
	var temp model.Pasien

	for pass = 0; pass < rs.NPasien-1; pass++ {
		terpilih = pass
		for i = pass + 1; i < rs.NPasien; i++ {
			if urutSebelum(rs.Pasien[i], rs.Pasien[terpilih], kunci, naik) {
				terpilih = i
			}
		}
		temp = rs.Pasien[pass]
		rs.Pasien[pass] = rs.Pasien[terpilih]
		rs.Pasien[terpilih] = temp
	}
	rs.NPasien = rs.JumlahPasien()
}

func insertionSort(rs *model.Data, kunci int, naik bool) { //?Insertion Sort
	var pass, i int
	var temp model.Pasien

	for pass = 1; pass < rs.NPasien; pass++ {
		temp = rs.Pasien[pass]
		i = pass - 1
		for i >= 0 && urutSebelum(temp, rs.Pasien[i], kunci, naik) {
			rs.Pasien[i+1] = rs.Pasien[i]
			i--
		}
		rs.Pasien[i+1] = temp
	}
	rs.NPasien = rs.JumlahPasien()
}

// Urutkan menampilkan menu pengurutan pasien.
func Urutkan(rs *model.Data) { //?Procedure menu pengurutan pasien
	var daftar []tampilan.OpsiMenu
	var kunci int
	var naik bool

	daftar = []tampilan.OpsiMenu{
		{Label: "Nama (Selection Sort)", Kode: kunciNama},
		{Label: "Tanggal Pemeriksaan (Insertion Sort)", Kode: kunciTanggal},
		{Label: "Biaya (Insertion Sort)", Kode: kunciBiaya},
		{Label: "ID (Insertion Sort)", Kode: kunciID},
	}
	kunci = tampilan.PilihMenu("Urutkan Pasien Berdasarkan", daftar, "Kembali")
	if kunci == 0 {
		return
	}
	fmt.Println("1. Naik (A-Z / terkecil / terlama)  2. Turun (Z-A / terbesar / terbaru)")
	naik = tampilan.BacaRentang("Pilihan: ", 1, 2) == 1
	if kunci == kunciNama {
		selectionSort(rs, kunci, naik)
	} else {
		insertionSort(rs, kunci, naik)
	}
	fmt.Println("Data Pasien berhasil diurutkan")
	TampilkanSemua(rs)
}
