package pasien

import (
	"testing"

	"github.com/umarmanggar/MCU/internal/model"
)

func dataUji() *model.Data {
	rs := model.NewData()
	rs.Pasien[0] = model.Pasien{ID: 30, Nama: "Charlie", Biaya: 900000, Ada: true}
	rs.Pasien[1] = model.Pasien{ID: 10, Nama: "alice", Biaya: 350000, Ada: true}
	rs.Pasien[2] = model.Pasien{ID: 99, Nama: "dihapus", Ada: false}
	rs.Pasien[3] = model.Pasien{ID: 20, Nama: "Bob", Biaya: 2500000, Ada: true}
	rs.NPasien = 4
	return rs
}

func urutanNama(rs *model.Data) []string {
	var hasil []string
	for i := 0; i < rs.NPasien; i++ {
		hasil = append(hasil, rs.Pasien[i].Nama)
	}
	return hasil
}

func samaUrutan(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSelectionSortNama(t *testing.T) {
	rs := dataUji()
	selectionSort(rs, kunciNama, true)
	if want := []string{"alice", "Bob", "Charlie"}; !samaUrutan(urutanNama(rs), want) {
		t.Errorf("naik = %v, want %v (huruf besar/kecil tidak berpengaruh)", urutanNama(rs), want)
	}
	selectionSort(rs, kunciNama, false)
	if want := []string{"Charlie", "Bob", "alice"}; !samaUrutan(urutanNama(rs), want) {
		t.Errorf("turun = %v, want %v", urutanNama(rs), want)
	}
}

func TestInsertionSortBiaya(t *testing.T) {
	rs := dataUji()
	insertionSort(rs, kunciBiaya, true)
	if want := []string{"alice", "Charlie", "Bob"}; !samaUrutan(urutanNama(rs), want) {
		t.Errorf("biaya naik = %v, want %v", urutanNama(rs), want)
	}
}

func TestSortMenaruhSlotKosongDiAkhirDanMemadatkanBatas(t *testing.T) {
	rs := dataUji()
	insertionSort(rs, kunciID, true)
	if rs.NPasien != 3 {
		t.Fatalf("NPasien = %d, want 3 setelah slot kosong dipadatkan", rs.NPasien)
	}
	for i := 0; i < rs.NPasien; i++ {
		if !rs.Pasien[i].Ada {
			t.Fatalf("slot kosong ada di indeks %d, seharusnya semua di belakang", i)
		}
	}
}

func TestBinarySearch(t *testing.T) {
	rs := dataUji()
	insertionSort(rs, kunciID, true)
	for _, id := range []int{10, 20, 30} {
		idx := binarySearch(rs, id)
		if idx == -1 || rs.Pasien[idx].ID != id {
			t.Errorf("binarySearch(%d) = %d, tidak menemukan ID", id, idx)
		}
	}
	for _, id := range []int{0, 15, 99, 1000} {
		if binarySearch(rs, id) != -1 {
			t.Errorf("binarySearch(%d) seharusnya -1", id)
		}
	}
}
