package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Buku struct {
	ID      int
	Judul   string
	Penulis string
	Stok    int
}
type Pinjam struct {
	ID      int
	Nama    string
	Id_Buku int
}

func main() {
	buku := []Buku{
		{1, "One Piece", "Oda", 20},
		{2, "Naruto", "Kishimoto", 40},
		{3, "Bleach", "Kubo", 5},
		{4, "Attack on Titan", "Isayama", 15},
		{5, "Demon Slayer", "Gotouge", 25},
		{6, "Jujutsu Kaisen", "Akutami", 12},
		{7, "Chainsaw Man", "Fujimoto", 18},
		{8, "Spy x Family", "Endo", 30},
		{9, "Hunter x Hunter", "Togashi", 8},
		{10, "Fullmetal Alchemist", "Arakawa", 14},
	}
	pinjam := []Pinjam{}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n----------------------------")
		fmt.Println("Pilih tindakan:")
		fmt.Println("1. Tampilkan Daftar Buku")
		fmt.Println("2. Tambah Buku")
		fmt.Println("3. Ubah informasi buku")
		fmt.Println("4. Hapus berdasarkan judul")
		fmt.Println("5. Mencari buku berdasarkan judul")
		fmt.Println("6. Pinjam Buku")
		fmt.Println("7. Kembalikan Buku")
		fmt.Println("8. Daftar Pinjam")
		fmt.Println("9. Selesai")
		fmt.Print("Pilih (1-9): ")

		if scanner.Scan() {
			input := strings.TrimSpace(scanner.Text())

			switch input {
			case "1":
				fmt.Println("Daftar Buku yang tersedia")
				for _, data := range buku {
					fmt.Printf("Id : %d \n Judul : %s \n Pencipta : %s \n Stok : %d \n ", data.ID, data.Judul, data.Penulis, data.Stok)
				}
			case "2":
				fmt.Println("Masukan Informasi Buku yang ingin ditambah dengan format [judul , pencipta , stok]")
				if scanner.Scan() {
					input := strings.TrimSpace(scanner.Text())
					data, err := ParseBukuInput(input)
					if err != nil {
						fmt.Println(err)
						break
					}
					datasebelum, _, ditemukan := Cari_judul(buku, data.Judul)
					if ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s sudah tersedia\n", datasebelum.Judul)
						break
					}

					buku = append(buku,
						Buku{ID: len(buku) + 1, Judul: data.Judul, Penulis: data.Penulis, Stok: data.Stok},
					)
					fmt.Printf("Buku dengan judul '%s' berhasil ditambah\n", data.Judul)
				}
			case "3":
				fmt.Println("Masukan Informasi Buku yang ingin diubah dengan format [Judul, pencipta, stok]")
				if scanner.Scan() {
					input := strings.TrimSpace(scanner.Text())
					data, err := ParseBukuInput(input)
					if err != nil {
						fmt.Println(err)
						break
					}
					buku, _, ditemukan := Cari_judul(buku, data.Judul)
					if !ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s tidak tersedia\n", data.Judul)
						break
					}
					buku.Penulis = data.Penulis
					buku.Stok = data.Stok
					fmt.Printf("Buku dengan judul %s berhasil diubah\n", buku.Judul)
				}
			case "4":
				fmt.Println("Masukan Judul Buku yang ingin dihapus")
				if scanner.Scan() {
					input := strings.TrimSpace(scanner.Text())
					data, idx, ditemukan := Cari_judul(buku, input)
					if !ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s tidak tersedia\n", data.Judul)
						break
					}
					judul := data.Judul
					buku = append(buku[:idx], buku[idx+1:]...)
					fmt.Printf("Buku dengan judul %s berhasil dihapus\n", judul)
				}
			case "5":
				fmt.Println("Masukan Judul Buku yang ingin dicari")
				if scanner.Scan() {
					input := strings.TrimSpace(scanner.Text())
					data, _, ditemukan := Cari_judul(buku, input)
					if !ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s tidak tersedia\n", data.Judul)
						break
					}
					fmt.Printf("Id : %d \n Judul : %s \n Pencipta : %s \n Stok : %d \n ", data.ID, data.Judul, data.Penulis, data.Stok)

				}
			case "6":
				fmt.Println("Masukan Nama anda dan Judul Buku yang ingin dipinjam dengan format [ nama, judul] ")
				if scanner.Scan() {
					input := strings.TrimSpace(scanner.Text())
					parts := strings.Split(input, ",")
					if len(parts) != 2 {
						fmt.Println("format salah, gunakan format: nama, judul")
						break
					}
					data, _, ditemukan := Cari_judul(buku, parts[1])
					if !ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s tidak tersedia\n", parts[1])
						break
					}
					ditemukan, jumlah := CekPinjam(parts[0], data.ID, pinjam)
					if ditemukan {
						fmt.Printf("Gagal, Buku dengan judul %s sedang anda pinjam\n", data.Judul)
						break
					}
					if jumlah >= 3 {
						fmt.Println("Gagal, tidak boleh meminjam lebih dari 3 buku")
						break
					}
					pinjam = append(pinjam, Pinjam{
						ID: len(pinjam) + 1, Id_Buku: data.ID, Nama: parts[0],
					})
					data.Stok -= 1
					fmt.Printf("Berhasil, Buku dengan judul %s berhasil dipinjam\n", data.Judul)
				}
			case "7":
				fmt.Print("Masukkan nama Anda: ")
				if !scanner.Scan() {
					break
				}
				nama := strings.TrimSpace(scanner.Text())
				if nama == "" {
					fmt.Println("Gagal, nama tidak boleh kosong")
					break
				}

				_, jumlah := CekPinjam(nama, 0, pinjam)
				if jumlah == 0 {
					fmt.Println("Gagal, Anda belum meminjam buku")
					break
				}

				bukuByID := make(map[int]int, len(buku))
				for i, b := range buku {
					bukuByID[b.ID] = i
				}

				fmt.Println("Daftar buku yang sedang Anda pinjam:")
				adaPinjamanUser := false
				for _, p := range pinjam {
					if strings.EqualFold(p.Nama, nama) {
						adaPinjamanUser = true
						if idxBuku, ok := bukuByID[p.Id_Buku]; ok {
							fmt.Printf("ID Pinjam: %d | ID Buku: %d | Judul: %s\n",
								p.ID, p.Id_Buku, buku[idxBuku].Judul)
						} else {
							fmt.Printf("ID Pinjam: %d | ID Buku: %d | Judul: (Buku tidak ditemukan)\n",
								p.ID, p.Id_Buku)
						}
					}
				}
				if !adaPinjamanUser {
					fmt.Println("Gagal, Anda belum meminjam buku")
					break
				}

				fmt.Print("Masukkan ID Pinjam yang ingin dikembalikan: ")
				if !scanner.Scan() {
					break
				}
				idPinjam, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
				if err != nil {
					fmt.Println("Gagal, ID Pinjam harus berupa angka")
					break
				}

				idxPinjam := -1
				for i, p := range pinjam {
					if p.ID == idPinjam && strings.EqualFold(p.Nama, nama) {
						idxPinjam = i
						break
					}
				}
				if idxPinjam == -1 {
					fmt.Println("Gagal, ID Pinjam tidak ditemukan atau bukan milik Anda")
					break
				}

				idBukuKembali := pinjam[idxPinjam].Id_Buku
				if idxBuku, ok := bukuByID[idBukuKembali]; ok {
					buku[idxBuku].Stok += 1
					fmt.Printf("Berhasil, buku '%s' telah dikembalikan. Stok sekarang: %d\n",
						buku[idxBuku].Judul, buku[idxBuku].Stok)
				} else {
					fmt.Println("Pinjaman dihapus, namun data buku tidak ditemukan di daftar buku")
				}

				pinjam = append(pinjam[:idxPinjam], pinjam[idxPinjam+1:]...)
			case "8":
				fmt.Println("Program selesai.")
				return
			default:
				fmt.Println("Pilihan tidak tersedia!")

			}

		}
	}
}

func Cari_judul(buku []Buku, input string) (*Buku, int, bool) {
	judul := strings.TrimSpace(input)
	for i, data := range buku {
		if strings.EqualFold(data.Judul, judul) {
			return &buku[i], i, true
		}
	}
	return nil, 0, false
}

func ParseBukuInput(input string) (Buku, error) {
	parts := strings.Split(input, ",")
	if len(parts) != 3 {
		return Buku{}, fmt.Errorf("format salah, gunakan format: judul, pencipta, stok")
	}

	inputJudul := strings.TrimSpace(parts[0])
	inputPencipta := strings.TrimSpace(parts[1])
	inputStok := strings.TrimSpace(parts[2])

	if inputJudul == "" || inputPencipta == "" {
		return Buku{}, fmt.Errorf("judul dan pencipta tidak boleh kosong")
	}

	stok, err := strconv.Atoi(inputStok)
	if err != nil {
		return Buku{}, fmt.Errorf("format salah, stok harus angka")
	}

	hasil := Buku{

		Judul:   inputJudul,
		Penulis: inputPencipta,
		Stok:    stok,
	}

	return hasil, nil
}
func CekPinjam(input string, id int, pinjam []Pinjam) (bool, int) {
	jumlah := 0
	nama := strings.TrimSpace(input)
	for _, p := range pinjam {
		if strings.EqualFold(p.Nama, nama) {
			if p.Id_Buku == id {
				return true, jumlah
			}
			jumlah++
		}
	}
	return false, jumlah
}
