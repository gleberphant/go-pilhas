# go-pilhas

[![Go Reference](https://pkg.go.dev/badge/github.com/gleberphant/go-pilhas.svg)](https://pkg.go.dev/github.com/gleberphant/go-pilhas)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)



Biblioteca simples e leve em Go com implementações de **Pilha (`Stack` — LIFO)** e **Fila (`Queue` — FIFO)** utilizando **Generics**.


## Instalação

```bash
go get github.com/gleberphant/go-pilhas
```

## Uso básico

### Pilha (`Stack` — LIFO: *Last In, First Out*)

```go
package main

import (
	"fmt"

	gopilhas "github.com/gleberphant/go-pilhas"
)

func main() {
	pilha := gopilhas.NewStack[string]()

	pilha.Push("1")
	pilha.Push("2")
	pilha.Push("3")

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
3
2
1
```

### Fila (`Queue` — FIFO: *First In, First Out*)

```go
package main

import (
	"fmt"

	gopilhas "github.com/gleberphant/go-pilhas"
)

func main() {
	fila := gopilhas.NewQueue[string]()

	fila.Queue("1")
	fila.Queue("2")
	fila.Queue("3")

	for {
		item, err := fila.Dequeue()
		if err != nil {
			break
		}
		fmt.Println(item)
	}
}
```

Saída:

```text
1
2
3
```

## Uso com outros tipos (Generics)

Por utilizarem *generics* (`[T any]`), tanto `Stack` quanto `Queue` aceitam qualquer tipo, incluindo tipos primitivos ou `struct`s personalizadas. O valor zero também já está pronto para uso:

```go
var numeros gopilhas.Stack[int]
numeros.Push(10)
numeros.Push(20)
ultimo, err := numeros.Pop() // 20, nil

var pedidos gopilhas.Queue[int]
pedidos.Queue(100)
pedidos.Queue(200)
primeiro, err := pedidos.Dequeue() // 100, nil
```

## API

### Pilha (`Stack`)

- **`type Stack[T any]`** — Estrutura genérica que representa uma pilha de elementos do tipo `T`.
- **`func NewStack[T any]() *Stack[T]`** — Cria e retorna um ponteiro para uma nova pilha vazia.
- **`func (s *Stack[T]) Push(item T)`** — Insere um novo elemento no topo da pilha.
- **`func (s *Stack[T]) Pop() (T, error)`** — Remove e retorna o elemento do topo da pilha. Caso esteja vazia, retorna o valor zero de `T` e o erro `"Stack is empty"`.

### Fila (`Queue`)

- **`type Queue[T any]`** — Estrutura genérica que representa uma fila de elementos do tipo `T`.
- **`func NewQueue[T any]() *Queue[T]`** — Cria e retorna um ponteiro para uma nova fila vazia.
- **`func (q *Queue[T]) Queue(item T)`** — Insere um novo elemento no final da fila.
- **`func (q *Queue[T]) Dequeue() (T, error)`** — Remove e retorna o primeiro elemento da fila. Caso esteja vazia, retorna o valor zero de `T` e o erro `"Queue is empty"`.

## Executando os testes

```bash
go test -v ./...
```

Para verificar a cobertura de testes:

```bash
go test -v -cover ./...
```

## Autor

Desenvolvido por **Handerson Gleber de Lima Cavalcanti** ([@gleberphant](https://github.com/gleberphant)).

Se o projeto lhe ajudou, considere me doar um café :
<a href="http://link.mercadopago.com.br/handersongleber" ><img src="https://img.shields.io/badge/Mercado%20Pago-00B1EA?logo=mercadopago&logoColor=fff&style=flat"></a>
<a href="https://www.paypal.com/donate/?business=GZCPGEVTCZ8VW&no_recurring=0&currency_code=USD" ><img src="https://img.shields.io/badge/PayPal-003087?logo=paypal&logoColor=fff&style=flat"></a>


</div>

## Licença

Distribuído sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.
