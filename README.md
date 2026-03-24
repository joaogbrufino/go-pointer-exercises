<p align="center">
  <img src="https://www.unirv.edu.br/icones2023/logo_24.png" alt="Logo UniRV"/>
</p>

<h1 align="center">
 Atividade  - Ponteiros
</h1>

### Estrutura

| Pasta | Conteúdo |
|-------|----------|
| ex1/main.go | Saldo, ponteiro, impressões e alteração via *p |
| ex2/main.go | AplicarDescontoValor vs AplicarDescontoReferencia |
| ex3/main.go | TrocarValores com fmt.Scan |

### Como executar (na pasta do projeto)

```bash
go run ./ex1
go run ./ex2
go run ./ex3
```

#### Exercício 1: 
imprime o valor, o endereço (p mostra algo como 0xc000...), o valor com *p, altera com *p = 750 e mostra que saldo mudou.

#### Exercício 2: 
por valor, a cópia local muda e o preco do main continua 100; por referência, o preço original vira 90.

#### Exercício 3: 
lê dois inteiros, mostra antes/depois da troca (5 e 8 viram 8 e 5 no teste).
