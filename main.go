package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	calculator := &ShippingCalculator{}
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Shipping Calculator ===")
		fmt.Println("1. Standard Shipping ($25.00)")
		fmt.Println("2. Express Shipping ($45.00)")
		fmt.Println("3. Overnight Shipping ($70.00)")
		fmt.Println("4. Plane Shipping ($100.00)")
		fmt.Println("0. Exit")
		fmt.Print("\nChọn loại giao hàng (0-3): ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			calculator.SetStrategy(&StandardShipping{})
			fmt.Printf("\nStandard Shipping cost is: %s\n", calculator.Calculate(""))
		case "2":
			calculator.SetStrategy(&ExpressShipping{})
			fmt.Printf("\nExpress Shipping cost is: %s\n", calculator.Calculate(""))
		case "3":
			calculator.SetStrategy(&OvernightShipping{})
			fmt.Printf("\nOvernight Shipping cost is: %s\n", calculator.Calculate(""))
		case "4":
			calculator.SetStrategy(&PlaneShipping{})
			fmt.Printf("\nPlane Shipping cost is: %s\n", calculator.Calculate(""))
		case "0":
			fmt.Println("\nCảm ơn bạn đã sử dụng!")
			return
		default:
			fmt.Println("\nLựa chọn không hợp lệ. Vui lòng chọn lại.")
		}
	}
}
