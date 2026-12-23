# 3. Nada é publicado sem uma pessoa

## Contexto

Um preço errado ou um link trocado prejudica quem confia no canal. Além disso, os termos do WhatsApp proíbem mensagens automáticas.

## Decisão

O programa só sugere. A pessoa aprova com o link de afiliado, recebe o texto e cola no canal.

As regras são garantidas no banco, não só no programa:

- Aprovar é um único `UPDATE` que confere o estado e a validade. Dois toques ao mesmo tempo aprovam uma vez.
- Um índice único permite só uma sugestão pendente por produto.
- Uma restrição impede oferta aprovada sem link.

O link só é aceito em `https` e nos endereços da própria loja. O texto sempre começa com o aviso de publicidade.

## Alternativas

- **Publicar sozinho:** mais rápido, porém contraria as regras do WhatsApp e tira a revisão.
- **Conferir o estado no programa e depois gravar:** duas aprovações simultâneas passariam pela conferência.

## Consequências

- Alguém precisa estar disponível dentro de 6 horas, ou a sugestão vence.
- A linha de comando pode ser trocada por Telegram ou WhatsApp sem mudar as regras.
- Quem tem acesso ao banco pode aprovar. Com o Telegram, será preciso conferir quem tocou no botão.
