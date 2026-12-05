/*
program Tabungan
kamus
	target, nabung, jumlahTabungan, jumlahHari : integer
algoritma
	input(target)
	jumlahTabungan <- 0
	jumlahHari <- 0
	while jumlahTabungan < target do
		input(nabung)
		jumlahTabungan <- jumlahTabungan + nabung
		jumlahHari <- jumlahHari + 1
	endwhile
	output(jumlahHari, jumlahTabungan)
endprogram
*/

package main
import "fmt"
func main() {
	var target, nabung, jumlahTabungan, jumlahHari int
	fmt.Scan(&target)
	for jumlahTabungan < target {
		fmt.Scan(&nabung)
		jumlahTabungan += nabung
		jumlahHari++
	}
	fmt.Println(jumlahHari, jumlahTabungan)
}
