package main

import "fmt"

func main() {
	saldo := 1000
	p := &saldo

	fmt.Println("Valor da variável saldo:", saldo)
	fmt.Println("Endereço de memória (ponteiro):", p)
	fmt.Println("Valor pela desreferenciação (*p):", *p)

	*p = 750

	fmt.Println("Novo saldo (variável original após alterar só pelo ponteiro):", saldo)
}
