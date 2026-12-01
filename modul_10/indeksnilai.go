package main
import "fmt"
func main() {
    var nilai, pctHadir float64
    var adaTubes bool
    var indeks rune
    fmt.Scan(&nilai, &adaTubes, &pctHadir)
    if nilai > 75 && adaTubes {
        indeks = 'A'
    } else if nilai > 65 {
        indeks = 'B'
    } else if nilai > 50 && pctHadir > 70 {
        indeks = 'C'
    } else {
        indeks = 'F'
    }
    fmt.Printf("Nilai %v dengan kehadiran %v%% dan tubes=%v, mendapat indeks %c\n",
        nilai, pctHadir, adaTubes, indeks)
}

/*
program IndeksNilai
kamus
    nilai, pctHadir : real
    adaTubes : boolean
    indeks : character
algoritma
    input(nilai, adaTubes, pctHadir)
    if nilai > 75 and adaTubes then
        indeks <- 'A'
    else if nilai > 65 then
        indeks <- 'B'
    else if nilai > 50 and pctHadir > 70 then
        indeks <- 'C'
    else
        indeks <- 'F'
    endif
    output(nilai, pctHadir, adaTubes, indeks)
Deskripsi Program :
Program ini mengubah nilai, status tugas besar (tubes), dan persentase kehadiran menjadi indeks huruf menggunakan else-if bertingkat. Kondisi diperiksa dari atas ke bawah dan hanya cabang pertama yang bernilai true yang dijalankan. Indeks A diberikan jika nilai di atas 75 dan mahasiswa mengerjakan tubes. Jika tidak, indeks B diberikan jika nilai di atas 65. Jika tidak, indeks C diberikan jika nilai di atas 50 dan kehadiran di atas 70%. Selain itu, indeksnya F. Di modul bagian ini hanya berupa potongan kode, sehingga saya melengkapinya dengan deklarasi variabel dan input. Variabel pctHadir saya simpan sebagai persen (0 sampai 100) agar sesuai dengan format %v%% pada output, sehingga syarat kehadirannya ditulis > 70.
*/