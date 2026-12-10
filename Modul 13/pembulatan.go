package main
import (
	"fmt"
	"math"
)
func main() {
	var x float64
	var batas, n int
	fmt.Scan(&x)
	batas = int(math.Ceil(x))
	n = int(math.Round(x * 10))
	for selesai := false; !selesai; {
		n++
		fmt.Println(float64(n) / 10)
		selesai = n >= batas*10
	}
}

/*
program PembulatanKeAtas
kamus
    x : real
    batas, n : integer
algoritma
    input(x)
    batas = ceil(x)
    n = round(x * 10) {n adalah bilangan dalam satuan sepersepuluh}
    repeat
        n = n + 1
        output(n / 10)
    until n >= batas * 10
endprogram
*/
