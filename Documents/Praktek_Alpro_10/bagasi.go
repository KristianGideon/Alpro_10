package main

import "fmt"

func main(){
	
	var barang int
	
	harga := 50000
	br := harga
	bs := harga + harga
	bb := harga + harga + harga
	
	fmt.Print("Masukkan bagasi: " )
	fmt.Scan(&barang)
	
	if barang >= 0 && barang <= 7  {
	fmt.Println("Kabin")
	fmt.Println("Gratis")
	}else if barang >= 8 && barang <= 20 {
	fmt.Print("Bagasi Ringan Rp.", br)
	}else if barang >= 21 && barang <= 30 {
	fmt.Print("Bagasi Sedang Rp.", bs)
	}else if barang >= 31 && barang < 50 {
	fmt.Print("Bagasi Berat Rp.", bb)
	}else if barang >= 50 {
	harga_awal := 150000
	tambahan := harga_awal + (barang-50) * 10000
	fmt.Println("Overload")
	fmt.Println("Kamu Kena Biaya Tambahan wkwkkwk", tambahan)
	}else {
	fmt.Println("Berat Tidak Valid")
	}
	
	
}
