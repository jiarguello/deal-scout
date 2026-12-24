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

Vem antes da loja real porque não depende de regra nem de acesso de terceiros.

- [ ] Separar a aprovação em uma interface e manter a linha de comando funcionando.
- [ ] Enviar cada sugestão e guardar a data de envio.
- [ ] Reenviar o que ficou sem data de envio.
- [ ] Aprovar quando a pessoa responde com o link; recusar com um botão.
- [ ] Aceitar só o usuário autorizado, em conversa privada.
- [ ] Conferir o preço de novo no momento da aprovação.
- [ ] Retirar o token de erros e registros, com teste.

## 3. Mercado Livre

- [ ] Ler os termos brasileiros sobre guardar preços. Pode começar já, e o resultado pode mudar a etapa.
- [ ] Autorizar o acesso e guardar cada renovação.
- [ ] Implementar `curation.Source`, com tempo limite, novas tentativas e teto de chamadas.
- [ ] Limitar a 5 sugestões por busca, as maiores quedas primeiro.

## 4. Rodar sozinho no Mac Mini

- [ ] Confirmar modelo, memória e saúde do disco.
- [ ] Copiar o que estiver na máquina e instalar o sistema.
- [ ] Rodar em contêiner, com as camadas de segurança da V1.0.
- [ ] Agendar a busca e o resumo diário, com aviso após 24 horas sem busca concluída.
- [ ] Fazer a cópia diária cifrada e testar a restauração.
- [ ] Tirar da tomada e ver se tudo volta.
- [ ] Rodar 7 dias seguidos e conferir a lista da V1.0.

## Depois

- Alertas pessoais, como "TV de 50 polegadas até R$ 2.000".
- Cupons da Shopee:
  1. buscar os cupons ativos;
  2. conferir se cada um vale para o produto e para o preço atual;
  3. calcular o novo preço e mostrar o cupom no texto.

  Antes de começar, é preciso achar uma fonte oficial de cupons: não encontramos esses dados na API de afiliados. O preço com cupom fica separado no histórico, para não parecer uma queda do preço normal.
