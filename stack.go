package gopilhas

import "errors"

// definir o struc stack com tipo generico T
type Stack[T any] struct {
	itens []T
}

// criar uma nova pilha
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{}
}

// inserir um novo item na pilha
func (s *Stack[T]) Push(item T) {
	s.itens = append(s.itens, item)
}

// retirar um item da pilha
func (s *Stack[T]) Pop() (T, error) {

	// verificar se esta vazio
	tamanho := len(s.itens)

	if tamanho < 1 {
		// se estiver vazio então retornar mensagem de error
		var vazio T
		return vazio, errors.New("Stack is empty")
	}

	// pegar o ultimo item do slice
	item := s.itens[tamanho-1]

	// remover o ultimo item do slice
	s.itens = s.itens[:tamanho-1]

	// retornar o ultimo item sem error
	return item, nil
}
