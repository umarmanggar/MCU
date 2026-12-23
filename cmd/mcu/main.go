// Command mcu adalah aplikasi layanan Medical Check Up berbasis terminal.
package main

import (
	"github.com/umarmanggar/MCU/internal/contoh"
	"github.com/umarmanggar/MCU/internal/menu"
	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

func main() {
	var rs *model.Data

	rs = model.NewData()
	contoh.Isi(rs)
	tampilan.Sambutan()
	tampilan.Jeda(3)
	tampilan.Cls()
	tampilan.Loading()
	menu.Awal(rs)
}
