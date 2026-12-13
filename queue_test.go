package gopilhas

import (
	"fmt"
	"testing"
)

func TestQueueDequeue(t *testing.T) {
	// testar se a pilha funcionou
	var fila Queue[string]

	fila.Queue("1")
	fila.Queue("2")
	fila.Queue("3")

	// comportamento fifo - primeiro entrar primeiro sair
	esperados := []string{"1", "2", "3"}

	for _, esperado := range esperados {
		item, err := fila.Dequeue()
		if err != nil {
			t.Fatalf("erro inesperado ao dar Dequeue: %v", err)
			break
		}

		if item != esperado {
			t.Errorf("esperava %q, recebeu %q", esperado, item)
		}

	}
	// testar fila vazia
	_, err := fila.Dequeue()
	if err == nil {
		t.Fatal("esperava fila vazia, mas fila contem itens")
	}

}

func TestQueueEmpty(t *testing.T) {
	var fila Queue[int]

	item, err := fila.Dequeue()
	if err == nil {
		t.Fatal("esperava erro fila vazia, mas recebeu nil")
	}
	if item != 0 {
		t.Errorf("esperava valor zero (0), recebeu %d", item)
	}
}

func ExampleQueue() {
	var fila Queue[string]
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

	// Output:
	// 1
	// 2
	// 3
}
