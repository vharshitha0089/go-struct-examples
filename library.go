package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Price  float64
}

func main() {
	book1 := Book{
		Title:  "Go Programming",
		Author: "Albert",
		Price:  600.90,
	}

	book2 := Book{
		Title:  "Data Structures",
		Author: "lakshmisha",
		Price:  699.50,
	}

	book3 := Book{
		Title:  "Operating Systems",
		Author: "john albert",
		Price:  700.50,
	}
	fmt.Println("Library Books")
	fmt.Println("-------------")

	fmt.Printf("Title: %s\n", book1.Title)
	fmt.Printf("Author: %s\n", book1.Author)
	fmt.Printf("Price: ₹%.2f\n\n", book1.Price)

	fmt.Printf("Title: %s\n", book2.Title)
	fmt.Printf("Author: %s\n", book2.Author)
	fmt.Printf("Price: ₹%.2f\n", book2.Price)

	fmt.Printf("Title: %s\n", book3.Title)
	fmt.Printf("Author: %s\n", book3.Author)
	fmt.Printf("Price: ₹%.2f\n", book3.Price)
}
