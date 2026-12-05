/*
program Planet
kamus
    status : string
    durasi, jumlahBadai, totalDurasi : integer
algoritma
    jumlahBadai <- 0
    totalDurasi <- 0
    input(status, durasi)
    while status = "Storm" do
        jumlahBadai <- jumlahBadai + 1
        totalDurasi <- totalDurasi + durasi
        input(status, durasi)
    endwhile
    output("Total Storm =", jumlahBadai)
    output("Total Duration =", totalDurasi, "minutes")
endprogram
*/

package main
import "fmt"
func main() {
	var status string
	var durasi, jumlahBadai, totalDurasi int
	fmt.Scan(&status, &durasi)
	for status == "Storm" {
		jumlahBadai++
		totalDurasi += durasi
		fmt.Scan(&status, &durasi)
	}
	fmt.Println("Total Storm =", jumlahBadai)
	fmt.Println("Total Duration =", totalDurasi, "minutes")
}