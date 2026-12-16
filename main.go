package main

import "fmt"

func main() {
	var inputVale int
	var inputValu2 int
	var method string
	fmt.Print("input a number: ")
	if _, err := fmt.Scan(&inputVale); err != nil {
		fmt.Println(" somerhin wrog")
	}
	fmt.Print("input method: ")
	fmt.Scan(&method)
	fmt.Print("input another number: ")
	fmt.Scan(&inputValu2)

	switch method {

	case "+":
		result := inputVale + inputValu2
		fmt.Println("result", result)
	case "-":
		result := inputVale - inputValu2
		fmt.Println("result", result)
	case "/":
		if inputVale == 0 || inputValu2 == 0 {
			fmt.Println("not devided by 0")
			return
		}
		result := inputVale / inputValu2
		fmt.Println("result", result)
	case "*":
		result := inputVale * inputValu2
		fmt.Println("result", result)
	default:
		fmt.Println("invalid input value")
	}

}
