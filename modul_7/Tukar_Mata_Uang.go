package main
import "fmt"
func main() {
	var dinar, dirham, fals, qirat int
	fmt.Scan(&qirat)
	dinar = qirat / 600
	dirham = qirat % 600 / 60
	fals = qirat % 600 % 60 / 6
	qirat = qirat % 600 % 60 % 6
	fmt.Println(dinar, dirham, fals, qirat)
}

//program mataUang
//kamus
// 	qirat, dinar, dirham, fals : integer
//algoritma
// 	input(qirat)
//	dinar <- qirat div 600
//	dirham <- (qirat mod 600) div 60
//	fals <- ((qirat mod 600) mod 60) div 6
//	qirat <- ((qirat mod 600) mod 60) mod 6
//	output(dinar, dirham, fals, qirat)
//endprogram