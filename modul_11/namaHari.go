package main
import "fmt"
func main() {
    var n int
    var hari string
    fmt.Scan(&n)
    switch n {
    case 1:
        hari = "Senin"
    case 2:
        hari = "Selasa"
    case 3:
        hari = "Rabu"
    case 4:
        hari = "Kamis"
    case 5:
        hari = "Jumat"
    case 6:
        hari = "Sabtu"
    case 7:
        hari = "Minggu"
    default:
        hari = "Hari Tidak Valid"
    }
    fmt.Println(hari)
}

/*
program NamaHari
kamus
    n : integer
    hari : string
algoritma
    input(n)
    depend on n
        n = 1 : hari <- "Senin"
        n = 2 : hari <- "Selasa"
        n = 3 : hari <- "Rabu"
        n = 4 : hari <- "Kamis"
        n = 5 : hari <- "Jumat"
        n = 6 : hari <- "Sabtu"
        n = 7 : hari <- "Minggu"
        otherwise : hari <- "Hari Tidak Valid"
    endepend
    output(hari)
endprogram
*/
