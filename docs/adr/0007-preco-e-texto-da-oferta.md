# 7. Preço e texto da oferta

## Contexto

A pessoa cola o texto aprovado no canal. O texto compara o preço normal com o preço da oferta, para o leitor ver a diferença. No teste com a API da Shopee, 10 de 20 produtos vieram com desconto de 0%, e 2 vieram com uma faixa de preços. A API não informa o preço "de", e não foram encontrados dados de cupom.

## Decisão

- Quando há uma faixa, guardar e comparar o **maior** preço.
- Sem um preço normal confiável, mostrar só o preço atual.
- Usar como preço normal a mediana do nosso histórico, a partir de 7 dias e só quando ela for maior que o preço atual. A regra de cálculo ainda pode mudar.
- Deixar cupons fora da V1.0. A linha não aparece.
- Seguir esta ordem: título informal, produto com detalhes, preço, link. Kits mostram também o valor por unidade, quando a quantidade for clara.

## Alternativas

- **Menor preço da faixa:** destaca mais a oferta, mas pode ser o preço de uma variação que o leitor não quer.
- **Calcular o "de" pelo percentual da loja:** funciona desde o primeiro dia, mas repete um desconto que não conferimos.

## Consequências

- Na primeira semana de um produto, o texto sai só com o preço atual.
- Uma promoção que só vale para a variação mais barata não é percebida.
