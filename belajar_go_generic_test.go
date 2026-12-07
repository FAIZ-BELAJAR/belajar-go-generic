package belajar_go_generic

import (
	"fmt"
	"reflect"
	"testing"
)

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
// Kita bisa memberikan lebih dari 1 type constraint parameter dengan memberikan | untuk pemisahan type parameter nya
// Contoh: [T type1 | type2 | typen]
// Hampir sama dengan di bahasa pemrograman lain seperti Java,c# dan lain lain, biasanya nama type parameter hanya menggunakan satu huruf misal, T, K, V, dan lain lain, walaupun bisa saja lebih dari satu huruf

// Type Constraint
// Di bahasa pemrograman seperti Java, C# dan lain lain, Type Paraemeter biasanya tidak perlu kita tentukan tipe datanya, berbeda dengan di Go lang
// Dari pengalaman yang dilakukan para pengembang Go-Lang, akhirnya di Go-Lang, type parameter nya wajib memiliki contraint
// Type Constraint merupakan aturan yang digunakan untuk menentukan tipe data yang diperbolehkan pada type parameter

func Jumlah[T int8 | int32 | int16 | int64](angka []T) T {
	var Hasil T
	for _, a := range angka {
		Hasil += a
	}

	return Hasil
}

// Menggunakan Type Parameter
// Setelah kita buat Type Parameter di function, selanjutnya kita bisa menggunakan Type Parameter tersebut sebagai tipe data di dalam function tersebut
// Misalnya digunakan untuk retrn type atau function parameter
// Kita cukup gunakan nama Type Parameter nya saja
// Type Parameter hanya bisa digunakan di functionnya saja, tidak bisa digunakan di luar function

func TestTypeParameter(t *testing.T) {
	var dataint64 = []int64{
		434, 324, 223, 423, 43, 423, 523, 523, 423, 52, 323, 4, 234, 423,
	}
	fmt.Println(Jumlah[int64](dataint64))
}

// Multiple Type Parameter
// Penggunaan Type Parameter bisa lebih dari satu, jika kita ingin menambahkan multiple Type Parameter, kita cukup gunakan tanda , (koma) sebagai pemisah antar type parameter
// Nama Type Paremeter harus berbeda. tidak boleh sama jika kita menambah type parameter lebih dari satu

func MultipleParameter[T1 any, T2 any](param T1, param2 T2) {
	fmt.Println(reflect.TypeOf(param))
	fmt.Println(reflect.TypeOf(param2))
}

func TestMultipleParam(t *testing.T) {
	MultipleParameter(int8(10), string("Makan"))
}

// Comparable
// Terdapat tipe data bernama comparable
// comparable merupakan interface yang diimplementasikan oleh tipe data yang bisa dibandingkan menggunakan != dan ==, seperti booleans, numbers, strings, pointer, channels, interfaces, array yang isinya ada comparable type, atau structs yang fields nya adalah comparable type

func ApakahSama[T comparable](p1 T, p2 T) bool {
	return p1 == p2
}

func TestComparable(t *testing.T) {
	fmt.Println(ApakahSama[string]("Makan", "makan"))
}

// Type Parameter Inheritance
// Go-Lang sendiri sebenarnya tidak memiliki pewarisan, namun seperti yang kita ketahui, jika kita membuat sebuah type yang sesuai dengan kontrak interface, maka dianggap sebagai implementasi interface tersebut
// Type Parameter juga mendukung hal serupa, kita bisa gunakan constraint dengan menggunakan interface, maka secara otomatis semua interface yang compatible dengan type constraint tersebut bisa kita gunakan

type Employee interface {
	GetName() string
}

type Orang struct {
	Nama string
}

func (o *Orang) GetName() string {
	return o.Nama
}

type Manager struct {
	Nama    string
	Jabatan string
	Gaji    float64
}

func (m *Manager) GetName() string {
	return m.Nama
}

func GetName[T Employee](parameter T) string {
	return parameter.GetName()
}

func TestTypeParameterInheritance(t *testing.T) {
	var tipe []Employee = []Employee{
		&Manager{
			Nama:    "Faiz",
			Jabatan: "CEO",
			Gaji:    100000000,
		},
		&Orang{
			Nama: "Mamat",
		},
	}

	for _, e := range tipe {
		fmt.Println(GetName[Employee](e))
	}
}

// Type Sets
// Salah satu fitur menarik di Go Lang generic adalah Type Sets
// Dengan fitur ini, kita bisa menentukan lebih dari satu tipe constraint yang diperbolehkan pada type parameter

// Membuat Type Set
// Type Set adalah sebuah interface
// Cara membuat Type Set

// type NamaTypeSet interface {
// 	type1 | type2 | typen
// }

// TypeSet hanya bisa digunakan pada type parameter, tidak bisa digunakan sebagai tipe data field atau variable
// Jika operator bisa digunakan di semua tipe data di dalam type set, maka operator tersebut bisa digunakan dalam kode generic

type Number interface {
	int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 |
		float32 | float64
}

func Min[T Number](first T, second T) T {
	if first > second {
		return second
	}

	return first
}

func TestTypeSet(t *testing.T) {
	fmt.Println(Min(12, 10))
}

// Type Declaration
// Kadang, kita sering membuat Type Declaration di Golang untuk tipe data lain, misal kita membuat tipe data Age untuk tipe data int
// Secara default, jika kita gunakan age sebagai type declarations untuk int, lalu kita membuat Type Set, yang berisi constraint int, maka tipe data Age dianggap tidak compatible dengan Type Set yang kita buat

type Age int

func TestTypeDeclaration(t *testing.T) {
	// fmt.Println(Min[int](Age(10), Age(6))) // ini tidak bisa, inilah masalahnya
}

// Type Approximation
// Untungnya, go-lang memiliki feature bernama Type Approximation dimana kita bisa menyebutkan bahwa semua constraint dengan tipe tersebut dan juga yang memiliki tipe dasarnya adalah tipe tersebut, maka bisa digunakan
// Untuk menggunakan Type Approximation, kita bisa gunakan tanda ~(tilde)

type NumberApproximation interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func MinDua[T NumberApproximation](first T, second T) T {
	if first > second {
		return second
	}

	return first
}

func TestTypeApproximation(t *testing.T) {
	fmt.Println(MinDua[Age](Age(10), Age(6))) // maka ini bisa dan sah
}

// Type Inference
// Type Inference merupakan fitur dimana kita tidak perlu menyebutkan type parameter ketika memanggil kode generic
// Tipe data dan Type Parameter bisa dibaca secara otomatis misal dari parameter yang kita kirim
// Namun perlu diingat, pada beberapa kasus, jika terjadi error karena Type Inference, kita bisa dengan mudah memperbaikkinya dengan cara menyebtkan Type Parameter nya saja

func TestTypeInference(t *testing.T) {
	fmt.Println(MinDua(Age(10), Age(6))) // tanpa perlu menuliskan kurung kotak
}

// Generic Type
// Sebelumnya kita sudah bahas tentang generic di function
// Generic juga bisa digunakan ketika membuat type

type Bag[T any] []T

func PrintBag[T any](bag Bag[T]) {
	for _, v := range bag {
		fmt.Println(v)
	}
}

func TestBag(t *testing.T) {
	numbers := Bag[int]{1, 2, 3, 4, 5}
	PrintBag(numbers)
	names := Bag[string]{"Faiz", "Hannan", "Hakim"}
	PrintBag(names)
}

// Generic Struct
// Struct juga mendukung generic
// Dengan menggunakan generic, kita bisa membuat field dengan tipe data yang sesuai dengan Type Parameter

type Data[T comparable, K any] struct {
	First  T
	Second K
}

func TestStructGeneric(t *testing.T) {
	var Data Data[uint64, string] = Data[uint64, string]{
		First:  12,
		Second: "Faiz",
	}

	fmt.Println("Data :", Data)
}

// Generic Method
// Selain di function, kita juga bisa tambahkan generic di method (function di struct)
// Namun, generic di methos merupakan generic yang terdapat di struct nya
// Kita wajib menyebutkan semua type parameter yang terdapat di struct, walaupun tidak kita gunakan misalnya, atau jika tidak ingin kita gunakan, kita bisa gunakan _(garis bawa) sebagai pengganti type parameter nya
// Method tidak bisa memiliki type parameter yang mirip dengan function

func (d *Data[_, _]) Informasi() {
	fmt.Printf("Ini adalah data dari data First: %v dan Second: %v", d.First, d.Second)
}

func TestGenericMethod(t *testing.T) {
	data := Data[int, bool]{
		First:  11,
		Second: true,
	}

	data.Informasi()
}

// Generic Interface
// Generic juga bisa kita gunakan di interface
// Secara otomatis, semua struct yang ingin mengikuti kontrak interface tersebut harus menggunakan generic juga

type GetterSetter[T comparable] interface {
	GetValue() T
	SetValue(v T)
}

type MyData[T comparable] struct {
	Data T
}

func (d *MyData[T]) GetValue() T {
	return d.Data
}

func (d *MyData[T]) SetValue(v T) {
	d.Data = v
}

func ChangeValue[T comparable](param GetterSetter[T], value T) T {
	param.SetValue(value)
	return param.GetValue()
}

func TestGenericInterface(t *testing.T) {
	data := MyData[int16]{}
	fmt.Println(ChangeValue[int16](&data, 11))
}

// In Line Type Constraint
// Sebelum-sebelumnya, kita selalu menggunakan type declaration atau type set ketika membuat type constraint di type parameter
// Sebenarnya tidak ada kewajiban kita harus membuat type declaration atau type set jika kita ingin membuat type parameter, kita bisa gunakan secara langsung (in line) pada type constraint, misalnya di awal kita sudah membahas tentang interface{}(kosong). tapi kita selalu gunakan type declaration any
// Jika kita mau, kita juga bisa langsung gunakan interface {int |float32|float64} dibanding membuat type set Number misalnya

func PertambahanBulatPositif[T uint8 | uint16 | uint | uint32 | uint64](a1 T, a2 T) T {
	return a1 + a2
}

func TestInLineTypeConstraint(t *testing.T) {
	fmt.Println(PertambahanBulatPositif[uint64](112, 112))
}

// Generic di Type Parameter
// Kadang pada kasus tertentu, ada kebutuhan kita menggunakan type parameter yang ternyata type tersebut juga generic atau memiliki type parameter
// Kita juga bisa menggnakan in line type constraint agar lebih mudah, dengan cara menambahkan type parameter selanjutnya misal
// [S interface{[]E}, E interface{}], artinya S harus slice element E, dimana E boleh tipe apapun
// [S[]E, E any], artinya S harus slice element E, dimana E boleh tipe apapun

func GetFirst[T []E, E any](data T) E {
	return data[0]
}

func TestGenericTypeParameter(t *testing.T) {
	datanya := []string{
		"Makan", "Atap", "Blay",
	}

	fmt.Println(GetFirst[[]string, string](datanya))
}
