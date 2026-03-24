package main

import "fmt"

func TrocarValores(a *int, b *int) {
	temp := *a
	*a = *b
	*b = temp
}

func main() {
	var n1, n2 int

	fmt.Print("Digite o primeiro número: ")
	fmt.Scan(&n1)
	fmt.Print("Digite o segundo número: ")
	fmt.Scan(&n2)

	fmt.Println("Antes da troca:", n1, n2)

	TrocarValores(&n1, &n2)

	fmt.Println("Depois da troca:", n1, n2)
}
