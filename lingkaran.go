package main
import "fmt"
func main(){
	var r float64
	fmt.Scan(&r)

	luas := 3.14 * r * r
	keliling := 2 * 3.14 * r

	fmt.Println("Luas = ", luas)
	fmt.Println("Keliling = ", keliling)
}
