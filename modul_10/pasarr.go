package main
import "fmt"
func main() {
	var daging, masakan string
	fmt.Scan(&daging, &masakan)
	if daging == "ayam" && masakan == "sop" {
		fmt.Println("Daging = ayam, Tambahan : sayur")
	}else if daging == "ayam" && masakan == "katsu" {
		fmt.Println("Daging = ayam, Tambahan : tepung")
	}else if daging == "sapi" && masakan == "teriyaki" {
		fmt.Println("Daging = sapi, Tambahan : bombay")
	}else if daging == "sapi" && masakan == "semur" {
		fmt.Println("Daging = sapi, Tambahan : kecap")
	}else{
		fmt.Println("Pilihan tidak ada")
	}
}

/*
program TambahanMasakan
Kamus
	daging, masakan : string
Algoritma
	input(daging, masakan)
	if daging = "ayam" and masakan = "sop" then
		output("Tambahan : sayur")
	else if daging = "ayam" and masakan = "katsu" then
		output("Tambahan : tepung")
	else if daging = "sapi" and masakan = "teriyaki" then
		output("Tambahan : bombay")
	else if daging = "sapi" and masakan = "semur" then
		output("Tambahan : kecap")
	else
		output("Tambahan : tidak ada")
	endif
endprogram   
*/