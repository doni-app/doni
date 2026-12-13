---

status: aceita
date: 2026-12-13
---

# Conferência da configuração no Go com `caarlos0/env`

## Contexto e problema

A configuração vem de variáveis de ambiente e é conferida na partida ([0080](0080-configuracao-por-variaveis-de-ambiente.md)).

## Opções consideradas

- `caarlos0/env`, com tags na struct
- À mão, com `os.Getenv`, no kit
- `envconfig`

## Decisão

Escolhida: **`caarlos0/env`**.

```go
type Config struct {
    Port         int      `env:"PORT" envDefault:"8080"`
    DatabaseURL  string   `env:"DATABASE_URL,required"`
    KafkaBrokers []string `env:"KAFKA_BROKERS,required"`
}
cfg, err := env.ParseAs[Config]() // faltou uma → erro dizendo qual
```

### Consequências

- Bom: a config fica descrita numa struct só, com padrão e obrigatoriedade à vista.
- Aceito: o `envconfig` está parado há anos.

## Mais informações

- Versão na decisão: v11.4.2.
