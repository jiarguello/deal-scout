# Deal Scout

Busca ofertas, guarda o preço de cada dia e sugere só o que está barato de verdade. Nada é publicado sem a aprovação de uma pessoa.

**Estado:** primeira etapa. O fluxo completo funciona pela linha de comando, com uma loja fictícia. A arquitetura e o escopo da V1.0 estão [em revisão](docs/v1.md).

## O problema

"De R$ 499 por R$ 299" não prova economia: o produto pode nunca ter custado R$ 499. O projeto compara o preço de hoje com os preços que ele mesmo registrou nos dias anteriores.

## Como funciona

1. **Buscar:** lê as ofertas de uma loja.
2. **Guardar:** grava o preço no PostgreSQL. O histórico nasce do uso; não é preciso importar nada.
3. **Avaliar:** com menos de 7 dias de histórico, usa o desconto anunciado e avisa que falta histórico. Depois disso, só sugere o menor preço já visto ou um preço ao menos 10% abaixo da mediana.
4. **Aprovar:** uma pessoa aprova ou recusa. Uma sugestão vence em 6 horas ou quando uma nova busca encontra outro preço.
5. **Publicar:** o programa entrega o texto, já com o aviso de publicidade, e a pessoa cola no canal.

## Testar

Você precisa de Go 1.27 e Docker. Copie `.env.example` para `.env`, troque a senha nas duas linhas e rode:

```sh
docker compose up -d --wait
set -a; . ./.env; set +a
go run ./cmd/deal-scout migrar
go run ./cmd/deal-scout historico-demo
go run ./cmd/deal-scout buscar
go run ./cmd/deal-scout pendentes
go run ./cmd/deal-scout aprovar -link https://example.com/meu-link 1
go run ./cmd/deal-scout publicada 1
```

No PowerShell, troque a segunda linha por:

```powershell
Get-Content .env | Where-Object { $_ -match '^\w+=' } | ForEach-Object { $n, $v = $_ -split '=', 2; Set-Item "env:$n" $v }
```

Rode `historico-demo` uma vez só: ele carrega preços inventados para mostrar a avaliação com histórico.

## Testes automáticos

```sh
go test ./...
```

Os testes do banco usam um PostgreSQL real e são pulados sem a variável `TEST_DATABASE_URL`. No CI eles são obrigatórios.

## Código

| Pasta | Responsabilidade |
| --- | --- |
| `internal/deal` | Regras: preço, histórico, avaliação e texto. Sem banco nem rede |
| `internal/curation` | O fluxo, da busca à aprovação |
| `internal/postgres` | Banco de dados e migrações |
| `internal/demo` | Loja fictícia |
| `cmd/deal-scout` | Linha de comando |

As decisões estão em [docs/adr](docs/adr), e os próximos passos em [docs/etapas.md](docs/etapas.md).

## Licença

[MIT](LICENSE). A fonte Geist, usada na página em `docs/`, segue a [SIL Open Font License](docs/fonts/LICENSE.txt).
