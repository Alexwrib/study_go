package main

import (
	"fmt"
	"postgres/feature1"
	"postgres/feature2"
	"postgres/features_postgres/simple_connection"
)

func main() {
	fmt.Println("Yoooo belo")
	feature1.Feature1()
	feature2.Feature2()
	simple_connection.CheckConnection()
}