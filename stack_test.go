package gopilhas

import (
	"fmt"
	"testing"
)

func TestPushAndPop(t *testing.T) {
	// testar se a pilha funcionou
	var pilha Stack[string]

	pilha.Push("1")
	pilha.Push("2")
	pilha.Push("3")

	// comportamento lifo - ultimo a entrar primeiro a sair
	esperados := []string{"3", "2", "1"}
	for _, esperado := range esperados {
		item, err := pilha.Pop()
		if err != nil {
			t.Fatalf("erro inesperado ao dar Pop: %v", err)
			break
		}

		if item != esperado {
			t.Errorf("esperava %q, recebeu %q", esperado, item)
		}

	}
	// testar pilha vazia
	_, err := pilha.Pop()
	if err == nil {
		t.Fatal("esperava pilha vazia, mas pilha contem itens")
	}

}

func TestStackEmpty(t *testing.T) {
	var pilha Stack[int]

	item, err := pilha.Pop()
	if err == nil {
		t.Fatal("esperava erro ao dar Pop em pilha vazia, mas recebeu nil")
	}
	if item != 0 {
		t.Errorf("esperava valor zero (0), recebeu %d", item)
	}
}

func ExampleStack() {
	var pilha Stack[string]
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

	// Output:
	// 3
	// 2
	// 1
}
