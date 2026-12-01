package main
import "fmt"
func main() {
	var a, b, hasil float64
	fmt.Scan(&a, &b)
	if b != 0 {
		hasil = a / b
		fmt.Println("Hasil pembagian adalah", hasil)
	} else {
		fmt.Println("Variabel b bernilai nol")
	}
	fmt.Println("Program selesai")
}

/*
program pembagian
kamus
	a, b, hasil : real
algoritma
	input(a, b)
	if b != 0 then
		hasil = a / b
		output("Hasil pembagian adalah", hasil)
	else
		output("Variabel b bernilai nol")
	endif
	output("Program selesai")
Deskripsi Program :
Program ini membaca dua bilangan real, yaitu a dan b, lalu menampilkan hasil a / b hanya jika b tidak bernilai nol. Jika b bernilai 0, program menampilkan pesan "Variabel b bernilai nol" agar tidak terjadi pembagian dengan nol. Kalimat "Program selesai" selalu tampil di akhir karena letaknya di luar percabangan.
*/