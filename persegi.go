package main
import "fmt"
func main(){
	var panjang, lebar int

	fmt.Scan(&panjang, &lebar)
	luas := panjang * lebar
	keliling := 2 * (panjang + lebar)
	fmt.Println("Luas = ", luas)
	fmt.Println("keliling = ", keliling)
}
