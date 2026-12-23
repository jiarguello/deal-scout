# Etapas

Cada etapa cabe em poucas sessões de 1 hora e termina com algo que funciona.

## 1. Fluxo completo com loja fictícia (pronta)

Para estudar, leia nesta ordem: `internal/deal/rules.go`, `internal/curation/curation.go`, `internal/postgres/store.go`.

Exercícios:

- [ ] Mude `MinDropFromMedian` para 20 e veja quais testes quebram. Explique o motivo de cada um.
- [ ] Adicione o comando `historico <número>`, que mostra os preços por dia de uma oferta.
- [ ] Explique em inglês, em dois minutos, por que `Approve` não consulta o estado antes de gravar.

## 2. Primeira loja real

- [ ] Confirmar as regras da loja sobre guardar preços.
- [ ] Implementar `curation.Source` com a API oficial, com tempo limite e limite de chamadas.
- [ ] Guardar as credenciais fora do código e dos registros.
- [ ] Conferir o preço de novo no momento da aprovação.

## 3. Aprovação pelo Telegram

- [ ] Enviar cada sugestão com botões de aprovar e recusar.
- [ ] Aceitar só o usuário autorizado.
- [ ] Receber o link de afiliado como resposta à mensagem.

## 4. Rodar sozinho

- [ ] Agendar a busca.
- [ ] Usar no banco um usuário com permissão mínima.
- [ ] Fazer backup e testar a restauração.

## Depois

- Alertas pessoais, como "TV de 50 polegadas até R$ 2.000".
- Página de apresentação.
