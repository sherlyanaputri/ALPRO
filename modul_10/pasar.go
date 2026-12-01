//program belanjaDaging
//kamus
//	daging, menu : string
//algoritma
//	input(daging, menu)
//	if daging == "ayam" then
//		if menu == "sop" then
//			output("Daging : ", daging)
//			output("Tambahan : sayur")
//		else if menu == "katsu" then
//			output("Daging : ", daging)
//			output("Tambahan : tepung")
//		else
//			output("tidak valid")
//		endif
//	else if daging == "sapi" then
//		if menu == "teriyaki" then
//			output("Daging : ", daging)
//			output("Tambahan : bombay")
//		else if menu == "semur" then
//			output("Daging : ", daging)
//			output("Tambahan : kecap")
//		else
//			output("tidak valid")
//		endif
//	else
//		output("tidak valid")
//	endif
//endprogram

package main
import "fmt"
func main() {
    var daging, menu string
    fmt.Scan(&daging, &menu)
    if daging == "ayam" {
        if menu == "sop" {
            fmt.Println("Daging :", daging)
            fmt.Println("Tambahan : sayur")
        } else if menu == "katsu" {
            fmt.Println("Daging :", daging)
            fmt.Println("Tambahan : tepung")
        } else {
            fmt.Println("tidak valid")
        }
    } else if daging == "sapi" {
        if menu == "teriyaki" {
            fmt.Println("Daging :", daging)
            fmt.Println("Tambahan : bombay")
        } else if menu == "semur" {
            fmt.Println("Daging :", daging)
            fmt.Println("Tambahan : kecap")
        } else {
            fmt.Println("tidak valid")
        }
    } else {
        fmt.Println("tidak valid")
    }
}