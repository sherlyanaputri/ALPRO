package main
import "fmt"
func main() {
    var a, b, hasil int
    fmt.Scan(&a, &b)
    hasil = 1
for i = 1; i <= b; i++ {
    hasil = hasil * a
	}
    fmt.Println(hasil)
}

//program Pangkat
//kamus
//    a, b, hasil : integer
//algoritma
//    input(a, b)
//    hasil = 1
//    hasil = 1
//    for i = 1 to b do
//    hasil = hasil * a
//    endfor
//    output(hasil)
//endprogram