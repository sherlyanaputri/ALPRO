package main
import "fmt"
func main() {
	const harga int = 20000
	const pajak float64 = 0.11

	var jumlah int
	fmt.Scan(&jumlah)
	total := float64(jumlah*harga) * (1 + pajak)
	fmt.Printf("%.0f\n", total)
}

//program kopi
//kamus
//    harga : integer = 20000
//    pajak : real = 0.11
//    jumlah : integer
//    total : real
//algoritma
//    input(jumlah)
//    total <- jumlah * harga * (1 + pajak)
//    output(total)
//endprogram