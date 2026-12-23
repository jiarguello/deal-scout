# 1. Go e PostgreSQL, com o mínimo de dependências

## Contexto

O projeto busca poucas ofertas por dia e precisa guardar preços e decisões. Ele também serve para praticar Go, arquitetura e segurança.

## Decisão

Um único programa em Go, com PostgreSQL. A única dependência direta é o driver `pgx`. As regras ficam em um pacote sem banco nem rede.

## Alternativas

- **Node:** daria conta do volume e exigiria menos aprendizado. Foi descartado porque aprender Go é um dos objetivos.
- **SQLite:** mais simples de instalar. Foi descartado porque transações simultâneas e restrições do PostgreSQL são parte do que se quer praticar.
- **ORM:** esconderia o SQL, que aqui é pequeno e importante.

## Consequências

- As regras são testadas em milissegundos, sem preparar nada.
- Rodar o projeto exige um PostgreSQL.
- O SQL é escrito e revisado à mão.
