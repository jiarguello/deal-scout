# 2. O histórico conta dias e é opcional no começo

## Contexto

Só o histórico mostra se o preço está baixo, mas ele não existe no primeiro dia. Contar capturas engana: três buscas no mesmo dia parecem três evidências e são uma só.

## Decisão

- Cada dia vale um preço, o menor daquele dia, no horário de São Paulo.
- O dia de hoje fica fora da conta. Assim, uma oferta nunca é comparada com ela mesma.
- Com menos de 7 dias, a sugestão se apoia no desconto anunciado, e isso é dito a quem aprova. O texto do canal não afirma nada sobre o histórico.
- Com 7 dias ou mais, o desconto anunciado deixa de decidir.
- A referência é a mediana, porque um único dia fora do normal quase não a move.

## Alternativas

- **Nota de 0 a 100 com vários fatores:** mais completa, porém difícil de explicar e de ajustar sem dados. Pode voltar quando houver histórico real.
- **Esperar 7 dias antes de sugerir:** mais seguro, mas o projeto ficaria mudo na primeira semana.

## Consequências

- Toda sugestão tem um motivo em uma frase.
- Os números 7, 10% e 15% são pontos de partida e devem ser revistos com dados reais.
- Falta confirmar se as regras de cada loja permitem guardar preços por 90 dias.
