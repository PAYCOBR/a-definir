# ADR 0033 — PF `data.analysis` field e `analysis_result` ao nível de `data`

- **Status**: accepted
- **Date**: 2026-06-24
- **Deciders**: human (payco), @pm
- **Layer**: 2-api, 1-domain

## Context

O endpoint `POST /verify/pf` retornava `analysis_result` embutido dentro de
`data.record`, misturando sinais de análise com dados pessoais do usuário.
Além disso, não havia campo `data.analysis` indicando o resultado geral da
análise no nível de `data` — o veredicto aparecia apenas em `message` (string
legível) e em `status` (success/error), que é sobre a saúde do serviço, não
do sujeito.

O fluxo PJ já usava `data.analysis` (objeto `PJAnalysisResult`) e `data.record`
sem `analysis_result` embutido. A inconsistência criava shapes diferentes entre
PF e PJ para a mesma camada `data`.

## Decision

1. **Adicionar `data.analysis`** ao envelope PF: um campo string sempre presente,
   contendo o código DA que resume o resultado da análise do pipeline:
   - `"DA-0001"` — Approved (pipeline completou e aprovado)
   - `"DA-0002"` — Rejected (rejeição de negócio genérica)
   - `"DA-0003"` — System Error
   - `"DA-0012"` — Document image validation did not pass
   - `"DA-0017"` — Political exposure detected
   - `"DA-0045"` — Local image validation failed
   Presente SEMPRE, inclusive quando BDC não foi chamado (curto-circuito
   em stages anteriores). Reutiliza o mesmo espaço de códigos DA usado em
   `message`.

2. **Elevar `analysis_result` para o nível de `data`**: remover
   `AnalysisResult []AnalysisResult` de `domain.Record` e adicionar
   `AnalysisResult []AnalysisResult` em `domain.EnvelopeData`.
   `omitempty` — ausente quando não há sinais.

3. **`data.record` limpo**: passa a conter apenas campos de dados do usuário
   (name, birth_date, gender, mothers_name, age, company_name, legal_name,
   sponsorships). Sem `analysis_result` embutido.

4. **PJ não afetado**: o PJ usa `PJRecord` (tipo separado) e `PJAnalysisResult`
   (objeto). O campo `any` de `EnvelopeData.Analysis` e o novo
   `EnvelopeData.AnalysisResult` são omitempty — o PJ não os popula.

## Consequences

- **Breaking change na API PF**: clientes que liam `data.record.analysis_result`
  devem migrar para `data.analysis_result`.
- Consistência estrutural entre PF e PJ: ambos usam `data.analysis` e
  `data.record` limpo.
- `data.analysis` oferece aos clientes um campo programático (código) separado
  da mensagem legível (`message`), facilitando decisões por código sem parse
  de string.

## Alternatives considered

- **`data.analysis` como objeto** (igual ao PJ): descartado — o PF não tem
  o conceito de `risk_level` + `signals[]`; uma string com o DA code é
  suficiente e mais simples para o caso PF.
- **Manter `analysis_result` dentro de `record`**: descartado — mistura
  metadados de análise com dados pessoais, tornando o record semanticamente
  inconsistente.
