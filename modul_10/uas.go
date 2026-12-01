//pprogram UAS
//kamus
//    t, h, k : integer
//    hasil : string
//algoritma
//    input(t, h, k)
//    hasil <- "TIDAK BOLEH UAS"
//    if h*100 >= 75*t and k >= 8 then
//        hasil <- "BOLEH UAS"
//    endif
//    output(hasil)
//endprogram

package main
import "fmt"
func main() {
    var t, h, k int
    var hasil string
    fmt.Scan(&t, &h, &k)
    hasil = "TIDAK BOLEH UAS"
    if h*100 >= 75*t && k >= 8 {
        hasil = "BOLEH UAS"
    }
    fmt.Println(hasil)
}