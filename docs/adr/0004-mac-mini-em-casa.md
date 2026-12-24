# 4. Rodar em um Mac Mini antigo, em casa

## Contexto

Há um Mac Mini parado, com 4 GB de memória. O programa faz poucas buscas por dia e passa quase todo o tempo esperando a rede.

## Decisão

A V1.0 roda nessa máquina. Ela só faz conexões de saída: nenhuma porta é aberta para a internet.

O sistema recomendado é o Debian 13 sem interface gráfica. Essa parte ainda está em revisão na [proposta da V1.0](../v1.md).

## Alternativas

- **Servidor alugado:** energia, internet e disco mais confiáveis. Foi descartado porque aproveitar a máquina parada é um dos objetivos.
- **Serviço gerenciado, sem servidor:** menos manutenção. Foi descartado porque cuidar da máquina e da segurança faz parte do que se quer praticar.

## Consequências

- Limites de memória são definidos desde o começo, porque outros serviços leves dividem a máquina.
- Uma queda de luz ou de internet para as buscas. Isso é aceitável, porque uma oferta perdida não causa dano.
- Correções, cópia de segurança e troca do disco são responsabilidade nossa.
