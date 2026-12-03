package main

import "fmt"

func main()  {
	productName := "Mechanical Keyboard"
	price := 150000
	subtotal := calculateSubtotal(int64(price), 3)

	fmt.Println("======= CASHIER SYSTEM =======")
	fmt.Println("")
	fmt.Printf("Product	: %v\n",productName)
	fmt.Printf("Price	: Rp%v\n",price)
	fmt.Printf("Subtotal:	Rp%v\n",subtotal)
	if subtotal >= 300000 {
		discount := calculateDiscount(subtotal, 10)
		fmt.Printf("Discount:	Rp%v\n",discount)
	} else {
		fmt.Printf("Total:	Rp%v\n\n",subtotal)
	}
	
	fmt.Println("==============================")
}

func calculateSubtotal(priceProduct, quantity int64) int64 {
	return priceProduct*quantity
}

func calculateDiscount(subtotal, percent int64) int64 {
	return subtotal * percent / 100
}