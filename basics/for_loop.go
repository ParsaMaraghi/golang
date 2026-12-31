package basics

func main() {
	// simple form
	// for i := 1; i <= 5; i++ {
	// 	fmt.Println(i)
	// }

	//iterate over collection
	// numbers := []int{1, 2, 3, 4, 5, 6}
	// for index, value := range numbers {
	// 	fmt.Print(index, value, "\n")
	// }

	// continue & break
	// for i := 1; i <= 10; i++ {
	// 	if 1%2 == 0 {
	// 		continue // continue the loop but skip the rest of lines
	// 	}
	// 	fmt.Println("Odd Number", i)
	// 	if i == 5 {
	// 		break // break out the loop on the 5th step
	// 	}
	// }

	// Astriks
	// rows := 5

	//outer loop
	// for i := 1; i <= rows; i++ {
	// 	// inner loop for spaces befor stars
	// 	for j := 1; j <= rows-i; j++ {
	// 		fmt.Print(" ")
	// 	}
	// 	// inner loop for stars
	// 	for k := 1; k <= 2*i-1; k++ {
	// 		fmt.Print("*")
	// 	}
	// 	fmt.Println() //  move to the next line

	// }

	// new feature in Go
	// for i := range 10 {
	// 	i++
	// 	fmt.Println(i)
	// }
	// fmt.Println("We have a lift off!")
}
