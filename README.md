# ARA 291 · Desintoxicação Digital

![Demonstração do ARA 291](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="120" alt="Logo do ARA 291: anel verde com folha"></p>

> **Pausas, limites e uso consciente das telas** — sem culpa, sem
> sermão: números claros e pausas com hora marcada.

O ARA 291 analisa uma semana de tempo de tela **que você mesmo
informar** (exportada ou anotada à mão), **100% local e privado** —
nada é coletado do seu aparelho. Ele compara com a sua meta, mostra
onde o tempo vai, mede o equilíbrio do hábito e monta um plano de
pausas programadas.

> **Ressalva de bem-estar:** isto é organização de hábitos, não
> diagnóstico nem tratamento. Se o uso de telas estiver afetando sono,
> humor, trabalho ou relações, procure um profissional de saúde.

## O que ele faz

- **Tempo por dia e por categoria** — média, nível de uso (Leve a
  Muito intenso), dias acima da meta e tendência da semana.
- **Equilíbrio 0–100** — penaliza excesso sobre a meta, dias acima
  dela, chuva de notificações (>80/dia) e aberturas compulsivas
  (>60/dia, com minutos por abertura).
- **Pausas programadas** — a cada 50 min de tela, nas refeições, 1 h
  antes de dormir e ao acordar, cada uma com duração e ideia prática.
- **Recomendações nomeadas** — categoria que concentra o tempo,
  notificações para silenciar/agrupar, apps para tirar da tela inicial.
- **Segredos mascarados** — `token=…`, `senha: …`, `Bearer …` viram
  `••••` em qualquer saída.

## Demonstração

Semana fictícia, offline e determinística (`./bin/ara291 demo`):

```text
ARA 291 · Desintoxicação Digital — Semana da Nina (fictícia)
Média: 4h59/dia (299 min) · nível Intenso · equilíbrio 72/100 · meta 4h30/dia
Dias acima da meta: 5 de 7 · tendência: estável (~296 min/dia)
Notificações: 120/dia · aberturas: 72/dia (4.1 min por abertura)
Por dia:
  - seg: 5h00 ⚠ acima da meta
  - ter: 4h47 ⚠ acima da meta
  - qua: 5h26 ⚠ acima da meta
  - qui: 4h30
  - sex: 5h26 ⚠ acima da meta
  - sáb: 5h28 ⚠ acima da meta
  - dom: 4h20
Por categoria:
  - social: 9h00 (25%)
  - vídeo: 8h47 (25%)
  - trabalho: 8h32 (24%)
  - mensagens: 5h58 (17%)
  - leitura: 2h40 (7%)
Pausas programadas:
  • a cada 50 min de tela — 10 min: levantar, água e olhar para longe (regra 20-20-20)
  • nas refeições — a refeição inteira: celular fora da mesa, em outro cômodo
  • 1 h antes de dormir — 60 min: modo noturno + livro, banho ou conversa sem tela
  • ao acordar — 30 min: luz do dia e café antes da primeira rolagem
```

![Print da interface verde escuro calmo](assets/print.png)

![Gráfico de tempo por dia gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Go 1.22+, só biblioteca padrão.

```sh
./bin/ara291 demo                      # demonstração offline
./bin/ara291 analisar exemplo/uso.json # analisa a semana do arquivo
./bin/ara291 grafico assets/grafico.svg
./bin/ara291 serve                     # UI em http://127.0.0.1:2910/
./bin/ara291 --version
```

A entrada é um JSON com `pessoa`, `metaMinutos` e `dias`
(`rotulo` + `usos` com `app`, `categoria`, `minutos`, `notificacoes`,
`aberturas`) — veja [`exemplo/uso.json`](exemplo/uso.json).

## API local

Servidor só em `127.0.0.1:2910`, sem rede externa:

| Rota | Descrição |
| --- | --- |
| `GET /` | anel de equilíbrio, semana e pausas (verde calmo) |
| `GET /api/health` | `{"ok":true,"agente":"ara291","porta":2910,…}` |
| `GET /api/demo` | resultado da demonstração em JSON |
| `POST /api/analisar` | corpo = JSON da semana → resultado |

## Testes

```sh
make test    # go vet + go test ./... -count=1 -v
make check   # testes + gráfico byte a byte + demo + exemplo
```

Cobrem análise, equilíbrio, validação, mascaramento, determinismo da
demo/gráfico, página (com a ressalva) e servidor (health, demo, POST,
404).

## Privacidade

Nada sai da sua máquina e nada é coletado: sem CDN, sem telemetria,
sem acesso ao seu aparelho. A semana que você colar é analisada em
memória e segredos nela são mascarados antes de qualquer exibição.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [`LICENSE`](LICENSE).
