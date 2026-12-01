package main
import "fmt"
func main() {
    var kode, jumlah int
    var genre string
    var harga, total int
    fmt.Println("=== BIOSKOP ===")
    fmt.Println("1. Action")
    fmt.Println("2. Comedy")
    fmt.Print("Pilih genre film: ")
    fmt.Scan(&kode)
    fmt.Print("Jumlah tiket: ")
    fmt.Scan(&jumlah)
    switch kode {
    case 1:
        genre = "Action"
        harga = 50000
    case 2:
        genre = "Comedy"
        harga = 40000
    default:
        fmt.Println("Pilihan tidak tersedia")
        return
    }
    if jumlah <= 0 {
        fmt.Println("Jumlah tiket tidak valid")
        return
    }
    total = harga * jumlah
    fmt.Println("\n=== DETAIL PEMESANAN ===")
    fmt.Println("Genre:", genre)
    fmt.Println("Harga:", harga)
    fmt.Println("Jumlah tiket:", jumlah)
    fmt.Println("Total pembayaran:", total)
}

/*
program PemesananTiketBioskop
kamus
    kode, jumlah, harga, total : integer
    genre : string
algoritma
    output("=== BIOSKOP ===")
    output("1. Action")
    output("2. Comedy")
    input(kode)
    input(jumlah)
    depend on kode
        kode = 1 : genre <- "Action"
                   harga <- 50000
        kode = 2 : genre <- "Comedy"
                   harga <- 40000
        otherwise : output("Pilihan tidak tersedia")
                    stop
    endepend
    if jumlah <= 0 then
        output("Jumlah tiket tidak valid")
        stop
    endif
    total <- harga * jumlah
    output("=== DETAIL PEMESANAN ===")
    output("Genre:", genre)
    output("Harga:", harga)
    output("Jumlah tiket:", jumlah)
    output("Total pembayaran:", total)
endprogram
*/