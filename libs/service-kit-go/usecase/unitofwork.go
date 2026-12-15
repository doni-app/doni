package usecase

import "context"

// UnitOfWork faz várias gravações numa transação só (ADR 0055).
//
// É a exceção declarada: o normal é o Save do repositório abrir a própria
// transação. Use só dentro de um serviço, com um comentário no caso de uso
// dizendo por quê:
//
//	// UnitOfWork: o saldo dos itens baixa junto com a criação do kit (ADR 0055).
//	err := c.UoW.Do(ctx, func(ctx context.Context) error {
//		if err := c.Stock.Save(ctx, stock); err != nil {
//			return err
//		}
//		return c.Kits.Save(ctx, kit)
//	})
//
// Os repositórios que recebem esse ctx entram na mesma transação. A
// implementação fica em postgres.Transactor.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
