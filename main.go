package main

import (
	"fmt"

	"github.com/gleberphant/go-pilhas/stack"
)

func main() {
	// testar se a pilha funcionou
	var pilha stack.Stack[string]

	pilha.Push("primeiro")
	pilha.Push("segundo")
	pilha.Push("terceiro")
	for {
		item, err := pilha.Pop()
		if err != nil {
			break
		}
		fmt.Printf("\n item >> %s", item)
	}
	fmt.Println()

}
