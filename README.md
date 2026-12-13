# go-pilhas

[![Go Reference](https://pkg.go.dev/badge/github.com/gleberphant/go-pilhas.svg)](https://pkg.go.dev/github.com/gleberphant/go-pilhas)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Biblioteca simples e leve em Go para manipulação de pilhas (*stacks* — LIFO: *Last In, First Out*) utilizando **Generics**.

## Instalação

```bash
go get github.com/gleberphant/go-pilhas
```

## Uso básico

```go
package main

import (
	"fmt"

	"github.com/gleberphant/go-pilhas/stack"
)

func main() {
	var pilha stack.Stack[string]

	pilha.Push("primeiro")
	pilha.Push("segundo")
	pilha.Push("terceiro")

	for {
		item, err := pilha.Pop()
		if err != nil {
			break
		}
		fmt.Println(item)
	}
}
```

Saída:

```text
terceiro
segundo
primeiro
```

## Uso com outros tipos (Generics)

Por utilizar *generics* (`Stack[T any]`), a pilha aceita qualquer tipo, incluindo tipos primitivos ou `struct`s personalizadas:

```go
var numeros stack.Stack[int]
numeros.Push(10)
numeros.Push(20)

ultimo, err := numeros.Pop() // 20, nil
if err != nil {
	// pilha vazia
}
```

## API

### `type Stack[T any]`

Estrutura genérica que representa uma pilha de elementos do tipo `T`. O valor zero (`var s stack.Stack[T]`) já está pronto para uso.

### `func (s *Stack[T]) Push(item T)`

Insere um novo elemento no topo da pilha.

### `func (s *Stack[T]) Pop() (T, error)`

Remove e retorna o elemento do topo da pilha.  
Caso a pilha esteja vazia, retorna o valor zero de `T` e um erro (`"Stack is empty"`).

## Executando os testes

```bash
go test -v ./...
```

Para verificar a cobertura de testes:

```bash
go test -v -cover ./...
```

## Licença

Distribuído sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.
