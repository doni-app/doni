// Package domain reúne os agregados do beneficiary (DDD tático, ADR 0045). Cada
// agregado ganha um pacote aqui dentro, internal/domain/<agregado>, com a
// factory, o Rehydrate, as regras e os erros (domainerr).
//
// Só entram a biblioteca padrão e os pacotes domainerr e id do kit: o
// depguard confere (ADR 0046). Modelo: apps/notification/internal/domain.
package domain
