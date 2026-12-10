package main
import "fmt"
func main() {
	var kata string
	var jumlah, counter int
	fmt.Scan(&kata, &jumlah)
	counter = 0
	for selesai := false; !selesai; {
		fmt.Println(kata)
		counter++
		selesai = counter >= jumlah
	}
}

/*
program UlangKata
kamus
    kata : string
    jumlah, counter : integer
algoritma
    input(kata, jumlah)
    counter = 0
    repeat
        output(kata)
        counter = counter + 1
    until counter >= jumlah
endprogram
*/