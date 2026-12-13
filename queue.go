package gopilhas

import "errors"

type Queue[T any] struct {
	itens []T
}

// criar uma nova fila
func NewQueue[T any]() *Queue[T] {

	return &Queue[T]{}
}

// adicionar itens
func (q *Queue[T]) Queue(item T) {

	q.itens = append(q.itens, item)
}

// remover item
func (q *Queue[T]) Dequeue() (T, error) {

	//verificar tamanho da fila
	tamanho := len(q.itens)

	// fila vazia
	if tamanho < 1 {
		//fila vazia
		var vazio T
		// retornar error
		return vazio, errors.New("Queue is empty")

	}
	var item T
	// pega primeiro item
	item = q.itens[0]

	// remove primeiro item
	q.itens = q.itens[1:]

	return item, nil
}
