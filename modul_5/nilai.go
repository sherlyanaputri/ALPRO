package main
import "fmt"
func main() {
	const (
		tugas		float32 = 0.15
		kuis		float32 = 0.15
		praktikum	float32 = 0.20
		uts			float32 = 0.25
		uas			float32 = 0.25
	)
	type mahasiswa struct {
		nama, nim									string
		nTugas, nKuis, nPraktikum, nUts, nUas, nAkhir float32
	}
	var m mahasiswa
	fmt.Scan(&m.nama, &m.nim, &m.nTugas, &m.nKuis, &m.nPraktikum, &m.nUts, &m.nUas)
	m.nAkhir = m.nTugas*tugas + m.nKuis*kuis + m.nPraktikum*praktikum + m.nUts*uts + m.nUas*uas
	fmt.Println("--- Data Mahasiswa ---")
	fmt.Println("NIM :", m.nim)
	fmt.Println("Nama :", m.nama)
	fmt.Printf("Nilai Tugas : %.2f\n", m.nTugas)
	fmt.Printf("Nilai Kuis : %.2f\n", m.nKuis)
	fmt.Printf("Nilai Praktikum : %.2f\n", m.nPraktikum)
	fmt.Printf("Nilai UTS : %.2f\n", m.nUts)
	fmt.Printf("Nilai UAS : %.2f\n", m.nUas)
	fmt.Printf("Nilai Akhir : %.2f\n", m.nAkhir)
}