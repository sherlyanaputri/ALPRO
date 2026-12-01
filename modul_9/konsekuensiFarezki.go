package main
import "fmt"
func main() {
    var aksi string
    var terlambat bool = false
    var bajuBasah bool = false
    fmt.Println("Pilih aksi Farezki :")
    fmt.Println("1. Naik mobil")
    fmt.Println("2. Naik motor")
    fmt.Print("aksi : ")
    fmt.Scan(&aksi)
    if aksi == "1" {
        terlambat = true
        fmt.Println("Konsekuensi 1 : Farezki terlambat masuk kuliah")
    }
    if aksi == "2" {
        bajuBasah = true
        fmt.Println("Konsekuensi 1 : Baju Farezki basah")
    }
    if aksi != "1" && aksi != "2" {
        fmt.Println("Aksi tidak valid")
    }
    if terlambat {
        fmt.Println("Konsekuensi 2 : Farezki mendapat pengurangan nilai")
    }
    if bajuBasah {
        fmt.Println("Konsekuensi 2 : Farezki harus membawa baju salin")
    }
}

//program konsekuensiFarezki
//kamus
//	aksi : string
//	terlambat, bajuBasah : boolean
//algoritma
//	terlambat := false
//	bajuBasah := false
//	output("Pilih aksi Farezki :")
//	output("1. Naik mobil")
//	output("2. Naik motor")
//	output("aksi : ")
//	input(aksi)
//	if aksi = "1" then
//		terlambat := true
//		output("Konsekuensi 1 : Farezki terlambat masuk kuliah")
//	endif
//	if aksi = "2" then
//		bajuBasah := true
//		output("Konsekuensi 1 : Baju Farezki basah")
//	endif
//	if aksi != "1" AND aksi != "2" then
//		output("Aksi tidak valid")
//	endif
//	if terlambat then
//		output("Konsekuensi 2 : Farezki mendapat pengurangan nilai")
//	endif
//	if bajuBasah then
//		output("Konsekuensi 2 : Farezki harus membawa baju salin")
//	endif
//endprogram