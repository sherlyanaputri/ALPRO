package main
import "fmt"
func main() {
	var x, y, j, jumlah int
	fmt.Scan(&x, &y)
	jumlah = 0
	for j = x; j <= y; j += 1 {
		jumlah = jumlah + j
	}
	fmt.Println(jumlah)
}

//program jumlahBilangan1
//kamus
//	x, y, j, jumlah : integer
//algoritma
//	input(x, y)
// 	jumlah <- 0
//	for j <- x to y do
//		jumlah <- jumlah + j
//	endfor
// 	output(jumlah)
//endprogram