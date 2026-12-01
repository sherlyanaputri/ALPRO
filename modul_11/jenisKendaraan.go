/*
program JenisKendaraan
kamus
    huruf : character
algoritma
    input(huruf)
    depend on huruf
        huruf = 'A' : output("Mobil")
        huruf = 'B' : output("Motor")
        huruf = 'C' : output("Sepeda")
        huruf = 'D' : output("Bus")
        otherwise   : output("Jenis Kendaraan Tidak Tersedia")
    endepend
endprogram
*/

package main
import "fmt"
func main() {
    var huruf rune
    fmt.Scanf("%c", &huruf)
    switch huruf {
    case 'A':
        fmt.Println("Mobil")
    case 'B':
        fmt.Println("Motor")
    case 'C':
        fmt.Println("Sepeda")
    case 'D':
        fmt.Println("Bus")
    default:
        fmt.Println("Jenis Kendaraan Tidak Tersedia")
    }
}
