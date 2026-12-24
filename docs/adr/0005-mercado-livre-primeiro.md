# 5. Mercado Livre como primeira loja

**Substituída pela [decisão 6](0006-shopee-primeiro.md).**

## Contexto

A V1.0 precisa de uma loja real. As duas candidatas são Mercado Livre e Shopee.

## Decisão

Começar pelo Mercado Livre, onde gerar o link de afiliado já é um passo conhecido e rápido. A pessoa gera o link e responde à sugestão com ele, e essa resposta é a aprovação.

A integração só começa depois de ler os termos brasileiros sobre guardar preços.

## Alternativas

- **Shopee:** a API gera o link sozinha, mas o acesso a ela passa por um pedido com análise manual. Continua sendo a segunda opção.
- **As duas juntas:** dobraria o trabalho antes de provar que o fluxo funciona.

## Consequências

- Cada aprovação exige gerar um link à mão.
- O acesso vence em 6 horas, e o código de renovação só vale uma vez. Perder esse código obriga a autorizar de novo.
- Se os termos impedirem o histórico, esta decisão precisa ser revista.
