package main
import "fmt"
func main(){
	var kendaraan string
	fmt.Scan(&kendaraan)
	switch kendaraan{
	case "A": 
		fmt.Println("Mobil")
	case "B":
		fmt.Println("Motor")
	case "C":
		fmt.Println("Sepeda")
	case "D":
		fmt.Println("Bus")
	default: 
		fmt.Println("Jenis kendaraan tidak tersedia")
	}
}