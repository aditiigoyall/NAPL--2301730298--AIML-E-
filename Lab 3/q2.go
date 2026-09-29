package main

import "fmt"

func modifyValue(x *int) {
	*x = 100
}

type Student struct {
	Name  string
	Age   int
	Marks float64
}

func main() {

	x := 50

	fmt.Println("Value of x:", x)
	fmt.Println("Address of x:", &x)
	fmt.Println("Value using pointer:", *(&x))

	fmt.Println("\nBefore modification:", x)

	modifyValue(&x)

	fmt.Println("After modification:", x)

	S1 := new(Student)

	S1.Name = "Jack"
	S1.Age = 22
	S1.Marks = 90.5

	fmt.Println("\nStudent Details:")
	fmt.Println("Name:", S1.Name)
	fmt.Println("Age:", S1.Age)
	fmt.Println("Marks:", S1.Marks)
}
