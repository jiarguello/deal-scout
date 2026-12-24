# Etapas

Cada etapa cabe em poucas sessões de 1 hora e termina com algo que funciona.

## 1. Fluxo completo com loja fictícia (pronta)

Para estudar, leia nesta ordem: `internal/deal/rules.go`, `internal/curation/curation.go`, `internal/postgres/store.go`.

Exercícios:

- [ ] Mude `MinDropFromMedian` para 20 e veja quais testes quebram. Explique o motivo de cada um.
- [ ] Adicione o comando `historico <número>`, que mostra os preços por dia de uma oferta.
- [ ] Explique em inglês, em dois minutos, por que `Approve` não consulta o estado antes de gravar.

As etapas 2 a 4 levam à [V1.0](v1.md) e ainda são uma proposta.

## 2. Aprovação pelo Telegram, com a loja fictícia

Vem antes da loja real porque não depende da liberação de ninguém.

- [ ] Separar a aprovação em uma interface e manter a linha de comando funcionando.
- [ ] Enviar cada sugestão com botões e guardar a data de envio.
- [ ] Reenviar o que ficou sem data de envio.
- [ ] Aceitar só o usuário autorizado, em conversa privada.
- [ ] Conferir o preço de novo no momento da aprovação.
- [ ] Retirar o token de erros e registros, com teste.

## 3. Primeira loja real

- [ ] Pedir o acesso à API. Pode começar já, em paralelo à etapa 2.
- [ ] Confirmar as regras da loja sobre guardar preços.
- [ ] Implementar `curation.Source`, com tempo limite, novas tentativas e teto de chamadas.
- [ ] Gerar o link de afiliado na aprovação.
- [ ] Limitar a 5 sugestões por busca, as maiores quedas primeiro.

## 4. Rodar sozinho

- [ ] Agendar a busca e o resumo diário.
- [ ] Avisar após 24 horas sem busca concluída.
- [ ] Usar no banco um usuário com permissão mínima.
- [ ] Fazer backup e testar a restauração.
- [ ] Rodar 7 dias seguidos e conferir a lista da V1.0.

## Depois

- Alertas pessoais, como "TV de 50 polegadas até R$ 2.000".
