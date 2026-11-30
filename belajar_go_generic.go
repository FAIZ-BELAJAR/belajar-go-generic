package belajar_go_generic

// Pengenalan Generic
// Generic adalah kemampuan menambahkan parameter type saat membuat function
// Berbeda dengan tipe data yang biasa kita gunakan di function, generic memungkinkan kita bisa mengubah ubah bentuk tipe data sesuai dengan yang kita mau
// Fitur generics baru ada sejak Ho-Lang bersi 1.18

// Manfaat Generic
// Pengecekan ketika proses kompilasi
// Tidak perlu manual menggunakan pengecekan tipe data dan konversi tipe data
// Memudahkan programmer membuat kode program yang generic sehingga bisa digunakan berbagai tipe data

// Contoh jika kita ingin melakukan operasi pada semua tipe data angka dan mereturn tipe data angka yang sama, maka akan sangat menyulitkan kita membuat funngsi 1 per satu, misal int8-int64, dll
// Generic akan mempermudah kita dengan memperbolehkan 1 fungsi itu menerima banyak jenis data yang kita tentukan

// Type Parameter
// Untuk menandai sebuah function merupakan tipe generic, kita perlu menambahkan Type Parameter pada function tersebut
// Pembuatan Type Paramter menggunakan tanda [] (kurung kotak), dimana di dalam kurung kotak tersebut, kita tentukan nama Type Parameter nya
// Hampir sama dengan di bahasa pemrograman lain seperti Java,c# dan lain lain, biasanya nama type parameter hanya menggunakan satu huruf misal, T, K, V, dan lain lain, walaupun bisa saja lebih dari satu huruf
type Angka interface {
	int8 | int32 | int16 | int64
}

func Jumlah[T Angka](angka ...T) T {
	var Hasil T
	for _, a := range angka {
		Hasil += a
	}

	return Hasil
}

func TestTypeParameter() {

}
