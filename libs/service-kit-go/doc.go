// Package servicekit reúne as peças comuns dos serviços em Go (ADR 0061).
//
// Cada pasta é um pacote independente; o serviço importa só o que usa:
//
//	domainerr  erros de domínio e o tipo de cada um (ADR 0056)
//	id         ids tipados com UUIDv7 (ADR 0051)
//	usecase    a interface comum e o Instrumented (ADR 0046)
//	rpcerr     erro de domínio → código do ConnectRPC
//	config     configuração por variáveis de ambiente (ADR 0080)
//	logging    slog em JSON, sem dados pessoais (ADR 0081)
//	telemetry  OpenTelemetry pelas variáveis OTEL_* (ADR 0031)
//	health     /livez e /readyz (ADR 0079)
//	auth       validação do JWT do Zitadel (ADR 0083)
//	postgres   pool do pgx e a transação no context (ADR 0055)
//	outbox     a tabela outbox e as linhas de evento (ADR 0020)
//	consumer   consumo do Kafka com inbox, tentativas e DLQ (ADR 0078)
//	server     o servidor HTTP com ConnectRPC e desligamento limpo
//	page       paginação por cursor: tamanho e token (ADR 0096)
//	kittest    Postgres, Kafka, migrações e tokens de verdade para os testes (ADR 0036)
//
// Os pacotes domainerr e id não dependem de nada de fora da biblioteca
// padrão: são os únicos que o domain/ dos serviços pode importar.
package servicekit
