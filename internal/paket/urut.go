package paket

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kunci pengurutan.
const (
	kunciNama  int = 1
	kunciBiaya int = 2
	kunciID    int = 3
)

func urutSebelum(x, y model.PaketMCU, kunci int, naik bool) bool { //?Function true jika x harus berada sebelum y; data kosong selalu di belakang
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
	var temp model.PaketMCU

	for pass = 0; pass < rs.NPaket-1; pass++ {
		terpilih = pass
		for i = pass + 1; i < rs.NPaket; i++ {
			if urutSebelum(rs.Paket[i], rs.Paket[terpilih], kunci, naik) {
				terpilih = i
			}
		}
		temp = rs.Paket[pass]
		rs.Paket[pass] = rs.Paket[terpilih]
		rs.Paket[terpilih] = temp
	}
	rs.NPaket = rs.JumlahPaket()
}

func insertionSort(rs *model.Data, kunci int, naik bool) { //?Insertion Sort
	var pass, i int
	var temp model.PaketMCU

	for pass = 1; pass < rs.NPaket; pass++ {
		temp = rs.Paket[pass]
		i = pass - 1
		for i >= 0 && urutSebelum(temp, rs.Paket[i], kunci, naik) {
			rs.Paket[i+1] = rs.Paket[i]
			i--
		}
		rs.Paket[i+1] = temp
	}
	rs.NPaket = rs.JumlahPaket()
}

// Urutkan menampilkan menu pengurutan paket.
func Urutkan(rs *model.Data) { //?Procedure menu pengurutan paket
	var daftar []tampilan.OpsiMenu
	var kunci int
	var naik bool

	daftar = []tampilan.OpsiMenu{
		{Label: "Nama (Selection Sort)", Kode: kunciNama},
		{Label: "Biaya (Insertion Sort)", Kode: kunciBiaya},
		{Label: "ID (Insertion Sort)", Kode: kunciID},
	}
	kunci = tampilan.PilihMenu("Urutkan Paket Berdasarkan", daftar, "Kembali")
	if kunci == 0 {
		return
	}
	fmt.Println("1. Naik (A-Z / termurah)  2. Turun (Z-A / termahal)")
	naik = tampilan.BacaRentang("Pilihan: ", 1, 2) == 1
	if kunci == kunciNama {
		selectionSort(rs, kunci, naik)
	} else {
		insertionSort(rs, kunci, naik)
	}
	fmt.Println("Data Paket berhasil diurutkan")
	TampilkanSemua(rs)
}
