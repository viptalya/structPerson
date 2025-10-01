package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func main() {

	fmt.Println("Введите имя и возраст.")

	var name string
	var age int

	fmt.Scanln(&name, &age)

	person := Person{Name: name, Age: age}

	Greed(person)
}

func Greed(person Person) {
	fmt.Printf("Hi, my name %v, I am %v years old.", person.Name, person.Age)
}
