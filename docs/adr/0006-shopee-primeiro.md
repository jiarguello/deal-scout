# 6. Shopee como primeira loja

Substitui a [decisão 5](0005-mercado-livre-primeiro.md).

## Contexto

O fluxo desejado compara preços e usa a comissão como desempate. Não foi encontrada uma API oficial de afiliados do Mercado Livre: a comissão e o link ficam no painel. A Shopee tem uma API para afiliados, e o acesso a ela já está liberado.

## Decisão

Começar pela Shopee, só pela API oficial, sem automação de tela nem uso de sessão do navegador.

## Alternativas

- **Mercado Livre pela API geral:** traz produtos e preços, mas não a comissão nem o link. Fica para depois.
- **Sessão da conta de afiliado:** automatizaria o link do Mercado Livre. Foi descartada porque não há autorização conhecida para isso, e a sessão dá acesso à conta inteira.

## Consequências

- Preço, percentual de desconto, comissão e link devem vir da mesma fonte. Falta confirmar com uma chamada real.
- A API informa um preço mínimo e um máximo por produto. Uma variação barata pode parecer uma queda, então as regras precisam tratar a faixa.
- A API não informa o preço "de", só o percentual de desconto.
- Os [termos públicos do programa](https://help.shopee.com.br/portal/10/article/124094-Programa-de-Afiliados-Shopee-Termos-e-Condi%C3%A7%C3%B5es) não falam em guardar preços. Falta conferir as regras da área de afiliados.
