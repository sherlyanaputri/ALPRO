/*
program PredikatNilai
kamus
    n : integer
algoritma
    input(n)
    depend on
        n >= 85 and n <= 100 : output("Predikat A")
        n >= 75 and n < 85   : output("Predikat B")
        n >= 65 and n < 75   : output("Predikat C")
        n >= 50 and n < 65   : output("Predikat D")
        n >= 0 and n < 50    : output("Predikat E")
        otherwise            : output("Nilai tidak valid")
    endepend
endprogram
*/

package main
import "fmt"
func main() {
    var n int
    fmt.Scan(&n)
    switch {
    case n >= 85 && n <= 100:
        fmt.Println("Predikat A")
    case n >= 75 && n < 85:
        fmt.Println("Predikat B")
    case n >= 65 && n < 75:
        fmt.Println("Predikat C")
    case n >= 50 && n < 65:
        fmt.Println("Predikat D")
    case n >= 0 && n < 50:
        fmt.Println("Predikat E")
    default:
        fmt.Println("Nilai tidak valid")
    }
}