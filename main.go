package main

import "fmt"

func main(){
	siswa := map[string]string{
		"nama": "Syamil Gymanstiar",
		"kelas": "XI - RPL",
		"hobi": "Badminton",
	}

	siswa["mapel"] = "Matematika"

	
	// fmt.Println("Nama: ", siswa["nama"])
	// fmt.Println("Kelas: ", siswa["kelas"])
	// fmt.Println("Hobi: ", siswa["hobi"])
	// fmt.Println("Mapel favorit: ", siswa["mapel"])
	
	// nilai := make(map[string]int)
	// nilai["wildan"] = 89
	// nilai["Syamil"] = 98

	// // Taking a value from map
	// val1 := nilai["Syamil"]
	// fmt.Println("\nNilai urutan 2: ", val1)

	// // Check does the key exists or not
	// val2, result := nilai["agus"]
	// fmt.Println("\nApakah Agus memiliki nilai? ", result)
	// fmt.Println("Nilai agus: ", val2)

	// // Delete key
	// delete(siswa, "hobi")
	// _, hasilval3 := siswa["hobi"]
	// fmt.Println("\nApakah hobi ada? ", hasilval3)

	// // Length of map
	// fmt.Println("\nPanjang kolom data: ", len(siswa))

	for index, val := range siswa{
		fmt.Printf("%v: %v\n", index, val)
	} 
}