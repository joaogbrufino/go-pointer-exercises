package main

import "fmt"

func AplicarDescontoValor(preco float64, desconto float64) {
	preco = preco - desconto
}

func AplicarDescontoReferencia(preco *float64, desconto float64) {
	*preco = *preco - desconto
}

func main() {
	preco := 100.0

	fmt.Println("Preço inicial:", preco)

	AplicarDescontoValor(preco, 10.0)
	fmt.Println("Após AplicarDescontoValor:", preco)

	AplicarDescontoReferencia(&preco, 10.0)
	fmt.Println("Após AplicarDescontoReferencia:", preco)
}
