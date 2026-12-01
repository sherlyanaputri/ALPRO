package main
import "fmt"
func main() {
	var harga, hargaDiskon1, hargaAkhir float64
	fmt.Scan(&harga)
	hargaDiskon1 = harga - (harga * 0.10)
	hargaAkhir = hargaDiskon1 - (hargaDiskon1 * 0.20)
	fmt.Printf("%.2f\n", hargaAkhir)
}