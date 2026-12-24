# 8. Monitoramento na VPS

## Contexto

O Mac Mini não pode ficar aberto para a internet. Já existe uma VPS com Prometheus e Grafana e com recursos sobrando. Um computador desligado não consegue avisar que parou.

## Decisão

A VPS só monitora. O Mac Mini envia as métricas, e a VPS alerta quando elas param de chegar ou quando passam 15 horas sem busca concluída. As buscas são às 7h, 11h e 17h, então o maior intervalo normal é de 14 horas.

O programa, o banco e as senhas ficam no Mac Mini.

## Alternativas

- **A VPS buscar as métricas**, que é o modo comum do Prometheus: exigiria abrir uma porta em casa ou criar uma rede privada entre as máquinas.
- **Rodar tudo na VPS:** resolveria luz e internet, mas deixaria o Mac Mini sem uso e juntaria este projeto aos produtos que já estão lá.
- **Só um resumo diário:** depende de alguém notar que ele não chegou.

## Consequências

- A VPS precisa aceitar dados de fora, por HTTPS e com uma senha usada só para isso.
- As métricas têm só contagens e horários, sem senhas nem dados pessoais.
- Falta escolher como enviar. O candidato é o Prometheus em [modo agente](https://prometheus.io/docs/prometheus/latest/prometheus_agent/) no Mac Mini, que lê o programa pela rede interna do Docker e repassa. A memória dele ainda precisa ser medida.
