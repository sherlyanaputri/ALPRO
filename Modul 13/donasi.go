package main
import "fmt"
func main() {
	var target, sumbangan, total, donatur int
	fmt.Scan(&target)
	for selesai := false; !selesai; {
		fmt.Scan(&sumbangan)
		donatur++
		total += sumbangan
		fmt.Printf("Donatur %d: Menyumbang %d. Total terkumpul: %d\n", donatur, sumbangan, total)
		selesai = total >= target
	}
	fmt.Printf("Target tercapai! Total donasi: %d dari %d donatur.\n", total, donatur)
}

/*
program Donasi
kamus
    target, sumbangan, total, donatur : integer
algoritma
    input(target)
    total = 0
    donatur = 0
    repeat
        input(sumbangan)
        donatur = donatur + 1
        total = total + sumbangan
        output("Donatur", donatur, ": Menyumbang", sumbangan, ". Total terkumpul:", total)
    until total >= target
    output("Target tercapai! Total donasi:", total, "dari", donatur, "donatur.")
endprogram
*/