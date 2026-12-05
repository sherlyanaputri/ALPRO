/*
program transaksiKantin
kamus
    hargaMakanan, jumlah, total, diskon, bayar : integer
algoritma
    jumlah <- 0
    total <- 0
    diskon <- 0
    input(hargaMakanan)
    while hargaMakanan != 0 do
        jumlah <- jumlah + 1
        total <- total + hargaMakanan
        input(hargaMakanan)
    endwhile
    if total >= 100000 then
        diskon <- total div 10
    endif
    bayar <- total - diskon
    output(jumlah, total, bayar)
endprogram
*/

package main
import "fmt"
func main() {
	var hargaMakanan, jumlah, total, diskon, bayar int
	fmt.Scan(&hargaMakanan)
	for hargaMakanan != 0 {
		jumlah++
		total += hargaMakanan
		fmt.Scan(&hargaMakanan)
	}
	if total >= 100000 {
		diskon = total / 10
	}
	bayar = total - diskon
	fmt.Println(jumlah, total, bayar)
}