package main
import "fmt"

type DataTransaksi struct{
	namabarang string
	jumlah int
	hargasatuan float64
	total_harga_barang float64
}

func main() {
	var data DataTransaksi
	
	fmt.Println("Informasi Transaksi")

	fmt.Scan(&data. namabarang, &data. jumlah, &data. hargasatuan)

	data. total_harga_barang = float64(data.jumlah) + data.hargasatuan
	
	fmt.Printf("total harga: Rp %.2f\n ", data.total_harga_barang)
}

//perbaiki lagi