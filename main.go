package main

import "fmt"

func test(txt string) {
	fmt.Printf("This is a test function %v", txt)
}

func add(num1, num2 float32) float32 {
	return num1 + num2
}
func sub(num1, num2 float32) float32 {
	return num1 - num2
}
func mul(num1, num2 float32) float32 {
	return num1 * num2
}
func div(num1, num2 float32) float32 {
	return num1 / num2
}

type Student struct {
	name string
	age  int
	id   int
}

func main() {
	// const name = "World"
	// pm := "BD"
	// var animal string = "Cat"
	// var age int
	// var uni string
	// var gpa float32
	// age = 10
	// uni = "Unitic University"
	// gpa = 3.5
	// fmt.Print("Unitic Exchange")
	// fmt.Println("Unitic Exchange Vision 2025")
	// fmt.Println(name, animal, age, uni, gpa, pm)
	// fmt.Print("Unitic Exchange\n")

	// fullName := "Srayo Sikder"
	// fmt.Printf("%v is from %v\n", fullName, name)

	// var name string

	// fmt.Print("Enter your name: ")
	// fmt.Scan(&name)
	// fmt.Printf("Hello, %v! Welcome to the program.\n", name)

	// var num1, num2 int
	// fmt.Printf("num1= ")
	// fmt.Scan(&num1)
	// fmt.Printf("num2= ")
	// fmt.Scan(&num2)

	// result := num1 + num2
	// fmt.Printf("%v+%v=%v\n", num1, num2, result)

	// result = num1 - num2
	// fmt.Printf("%v-%v=%v\n", num1, num2, result)

	// result = num1 * num2
	// fmt.Printf("%v*%v=%v\n", num1, num2, result)

	// var result2 = float32(num1) / float32(num2)
	// fmt.Printf("%v/%v=%v\n", num1, num2, result2)

	// result = num1 % num2
	// fmt.Printf("%v%%%v=%v\n", num1, num2, result)
	// var radius, area float32

	// fmt.Printf("Enter Radius : ")
	// fmt.Scan(&radius)

	// area = 3.1416 * radius * radius
	// fmt.Printf("Area of circle: %v\n", area)

	// number := 10
	// if number > 0 {
	// 	fmt.Printf("Positive\n")
	// } else if number < 0 {
	// 	fmt.Printf("Negative\n")
	// } else {
	// 	fmt.Printf("Zero\n")
	// }

	// number2 := 50

	// if number2 > 5 {
	// 	fmt.Printf("Number2 is greater than 5\n")
	// } else if number2 < 5 {
	// 	fmt.Printf("Number2 is less than 5\n")
	// } else {
	// 	fmt.Printf("Number2 is equal to 5\n")
	// }

	// digit := 5
	// switch digit {
	// case 1:
	// 	fmt.Printf("One\n")
	// case 5:
	// 	fmt.Printf("Five\n")
	// }

	// for i := 1; i <= 10; i++ {
	// 	fmt.Printf("%v ", i)
	// 	if i%2 == 0 {
	// 		fmt.Printf("Even\n")
	// 		continue
	// 	} else {
	// 		fmt.Printf("Odd\n")
	// 		break
	// 	}
	// }

	test("test passing argument")

	var num1, num2, result float32
	var option string

	fmt.Print("Enter first number: ")
	fmt.Scan((&num1))
	fmt.Print("Enter second number: ")

	fmt.Scan((&num2))
	fmt.Print("Enter operation (+, -, *, /): ")
	fmt.Scan((&option))

	switch option {
	case "+":
		result = add(num1, num2)
	case "-":
		result = sub(num1, num2)
	case "*":
		result = mul(num1, num2)
	case "/":
		result = div(num1, num2)
	default:
		fmt.Println("Invalid operation")
		return

	}
	fmt.Printf("Result: %v\n", result)

	sea := Student{"Anisul", 32, 1302020017}
	sea.age = 30
	fmt.Println(sea)
	fmt.Println(sea.id)
	fmt.Println(sea.name)
	fmt.Println(sea.age)

	var district = [5]string{"Dhaka", "Chittagong", "Khulna", "Rajshahi", "Sylhet"}
	for i := 0; i < len(district); i++ {
		fmt.Printf("District %v: %v\n", i+1, district[i])
	}
}
