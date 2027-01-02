# Etapa 1: JSON para XML da DPS

Um pacote `internal/dps` que recebe um pedido em JSON simples, valida e devolve o XML da DPS no leiaute 1.02. Sem assinatura, sem rede e sem CLI.

## Escopo

**Entra:** prestador MEI ou Simples Nacional (ME/EPP) que é o próprio emitente, tomador no Brasil com CNPJ ou CPF, serviço prestado no Brasil, ISSQN tributável e sem retenção.

**Fica fora, com erro claro:** empresa fora do Simples, retenção de ISSQN, deduções, descontos, exportação, obra, evento, intermediário, substituição de nota e grupo IBS/CBS. O IBS/CBS do Simples é a etapa 5.

## Entrada

```json
{
  "ambiente": "producao_restrita",
  "serie": 1,
  "numero": 1,
  "emissao": "2027-01-05T10:30:00-03:00",
  "competencia": "2027-01-05",
  "municipio_emissor": "3550308",
  "prestador": { "cnpj": "11222333000181", "regime": "mei" },
  "tomador": { "cnpj": "11444777000161", "nome": "Cliente Exemplo Ltda" },
  "servico": {
    "municipio_prestacao": "3550308",
    "codigo_tributacao_nacional": "010701",
    "descricao": "Suporte técnico & manutenção",
    "valor": "1500.00"
  }
}
```

- `regime`: `mei` ou `simples`.
- `tomador`: `cnpj` ou `cpf`, exatamente um dos dois.
- `percentual_tributos_simples`, na raiz: texto como `"6.00"`. Obrigatório para `simples`, proibido para `mei`.
- `valor` é texto com duas casas, para nunca passar por `float64`.
- Campo desconhecido é erro. Assim, `"retencao"` ou um nome digitado errado não some em silêncio.

## Saída

XML em UTF-8, numa linha só, sem espaço entre tags, sem prefixo de namespace e sem tag vazia. **A ordem das tags faz parte do esquema**: siga a tabela.

| Tag em `infDPS` | Valor |
|---|---|
| `@Id` | ver "Id da DPS" |
| `tpAmb` | `2` para `producao_restrita`, `1` para `producao` |
| `dhEmi` | `emissao` com fuso `±hh:00`, sem `Z` e sem fração de segundo |
| `verAplic` | nome e versão do programa, 1 a 20 caracteres, recebido por parâmetro |
| `serie`, `nDPS` | sem zeros à esquerda |
| `dCompet` | `competencia` |
| `tpEmit` | `1` (prestador) |
| `finNFSe` | `0` (nota regular) |
| `cLocEmi` | `municipio_emissor` |
| `prest/CNPJ` | CNPJ do prestador. Não envie nome nem endereço (E0121, E0128) |
| `prest/regTrib/opSimpNac` | `2` para MEI, `3` para ME/EPP |
| `prest/regTrib/regApTribSN` | `1`, só para ME/EPP (E0162, E0166) |
| `prest/regTrib/regEspTrib` | `0` (E0174, E0175) |
| `toma/CNPJ` ou `toma/CPF`, `toma/xNome` | dados do tomador |
| `indDest` | `0` (o destinatário é o tomador) |
| `serv/locPrest/cLocPrestacao` | `municipio_prestacao` |
| `serv/cServ/cTribNac` | `codigo_tributacao_nacional` |
| `serv/cServ/xDescServ` | `descricao` |
| `valores/vServPrest/vServ` | valor com ponto e duas casas |
| `valores/trib/tribMun/tribISSQN` | `1` (tributável) |
| `valores/trib/tribMun/tpRetISSQN` | `1` (não retido) |
| `valores/trib/totTrib/indTotTrib` | `0`, só para MEI (E0710) |
| `valores/trib/totTrib/pTotTribSN` | percentual, só para ME/EPP (E0712) |

`pAliq` não é enviado: é proibido para MEI (E0600) e para ME/EPP pelo Simples sem retenção (E0625, E0631).

## Id da DPS

45 posições: `DPS` + município emissor (7) + tipo de inscrição (`2` para CNPJ) + CNPJ (14) + série com zeros à esquerda (5) + número com zeros à esquerda (15). Se diferir dos campos, a nota é rejeitada com E0004.

```
DPS 3550308 2 11222333000181 00001 000000000000001
```

## Validações

Junte **todos** os erros e devolva de uma vez, cada um com o caminho do campo (`tomador.cnpj: dígito verificador inválido`).

| Campo | Regra | Origem |
|---|---|---|
| `serie` | 1 a 49999, faixa de aplicativo próprio | Anexo I, E0010 |
| `numero` | 1 a 999999999999999 | XSD |
| `emissao` | tem fuso, de hora cheia, entre -11:00 e +12:00 | XSD |
| `competencia` | data válida, não posterior ao dia da `emissao` | Anexo I, E0015 |
| municípios | 7 dígitos | XSD |
| CNPJ | 14 posições, `0-9A-Z`, dígitos verificadores certos, diferente de `00000000000000` | XSD, E0080, E0188 (só zeros: regra nossa) |
| CPF | 11 dígitos, dígitos verificadores certos, não todos iguais | XSD; Anexo I, E0206 (todos iguais: regra nossa) |
| prestador e tomador | raízes de CNPJ (8 posições) diferentes | Anexo I, E0202 |
| `nome` | 1 a 300 caracteres, não só espaços | XSD (só espaços: regra nossa) |
| `codigo_tributacao_nacional` | 6 dígitos | XSD |
| `descricao` | 1 a 2000 caracteres, não só espaços | XSD |
| `valor` | maior que zero, até 15 dígitos inteiros, duas casas | XSD (maior que zero: regra nossa) |
| `percentual_tributos_simples` | `0.00` a `99.99` | XSD |

**Dígito verificador do CNPJ com letras:** cada posição vale o código ASCII menos 48 (`0` vale 0, `A` vale 17). Os pesos vão de 2 a 9 da direita para a esquerda e recomeçam. Resto da divisão por 11 menor que 2 dá dígito 0; senão, 11 menos o resto. Os dois últimos dígitos são sempre numéricos.

**Dígito verificador do CPF:** os pesos vão de 2 em diante, da direita para a esquerda, sem recomeçar. O resto segue a mesma regra do CNPJ: menor que 2 dá dígito 0; senão, 11 menos o resto. CONFIRMAR: cálculo sem fonte oficial.

**Números repetidos (regra nossa):** a conta dos dígitos fecha nos dez CPFs de dígitos iguais (`00000000000` a `99999999999`) e no CNPJ `00000000000000`. Recuse todos com a mensagem `número com todos os dígitos iguais`.

Limites em caracteres contam runas, não bytes: `ã` é um caractere.

## Testes

Escreva nesta ordem e pare para revisão antes de implementar.

1. **CNPJ e CPF.** Válidos: `11222333000181`, `11444777000161`, `12ABC34501DE35`, CPF `52998224725`, `11144477735`, `10000003700`. Inválidos: último dígito trocado, tamanho errado, letra minúscula, os dez CPFs de dígitos repetidos e o CNPJ `00000000000000`.
2. **Id.** Os dois exemplos abaixo, mais um com CNPJ alfanumérico.
3. **Exemplo MEI** (o JSON acima), byte a byte:

```xml
<?xml version="1.0" encoding="UTF-8"?><DPS xmlns="http://www.sped.fazenda.gov.br/nfse" versao="1.02"><infDPS Id="DPS355030821122233300018100001000000000000001"><tpAmb>2</tpAmb><dhEmi>2027-01-05T10:30:00-03:00</dhEmi><verAplic>nfse-go-0.1.0</verAplic><serie>1</serie><nDPS>1</nDPS><dCompet>2027-01-05</dCompet><tpEmit>1</tpEmit><finNFSe>0</finNFSe><cLocEmi>3550308</cLocEmi><prest><CNPJ>11222333000181</CNPJ><regTrib><opSimpNac>2</opSimpNac><regEspTrib>0</regEspTrib></regTrib></prest><toma><CNPJ>11444777000161</CNPJ><xNome>Cliente Exemplo Ltda</xNome></toma><indDest>0</indDest><serv><locPrest><cLocPrestacao>3550308</cLocPrestacao></locPrest><cServ><cTribNac>010701</cTribNac><xDescServ>Suporte técnico &amp; manutenção</xDescServ></cServ></serv><valores><vServPrest><vServ>1500.00</vServ></vServPrest><trib><tribMun><tribISSQN>1</tribISSQN><tpRetISSQN>1</tpRetISSQN></tribMun><totTrib><indTotTrib>0</indTotTrib></totTrib></trib></valores></infDPS></DPS>
```

4. **Exemplo Simples**: `serie` 900, `numero` 42, `regime` `simples`, CPF `52998224725`, nome `Maria Exemplo`, código `010401`, descrição `Desenvolvimento de sistema\nParcela 1 de 3`, valor `0.50`, percentual `6.00`; o resto igual ao MEI:

```xml
<?xml version="1.0" encoding="UTF-8"?><DPS xmlns="http://www.sped.fazenda.gov.br/nfse" versao="1.02"><infDPS Id="DPS355030821122233300018100900000000000000042"><tpAmb>2</tpAmb><dhEmi>2027-01-05T10:30:00-03:00</dhEmi><verAplic>nfse-go-0.1.0</verAplic><serie>900</serie><nDPS>42</nDPS><dCompet>2027-01-05</dCompet><tpEmit>1</tpEmit><finNFSe>0</finNFSe><cLocEmi>3550308</cLocEmi><prest><CNPJ>11222333000181</CNPJ><regTrib><opSimpNac>3</opSimpNac><regApTribSN>1</regApTribSN><regEspTrib>0</regEspTrib></regTrib></prest><toma><CPF>52998224725</CPF><xNome>Maria Exemplo</xNome></toma><indDest>0</indDest><serv><locPrest><cLocPrestacao>3550308</cLocPrestacao></locPrest><cServ><cTribNac>010401</cTribNac><xDescServ>Desenvolvimento de sistema&#xA;Parcela 1 de 3</xDescServ></cServ></serv><valores><vServPrest><vServ>0.50</vServ></vServPrest><trib><tribMun><tribISSQN>1</tribISSQN><tpRetISSQN>1</tpRetISSQN></tribMun><totTrib><pTotTribSN>6.00</pTotTribSN></totTrib></trib></valores></infDPS></DPS>
```

5. **Validações.** Teste em tabela, um caso por linha da tabela acima, mais: dois erros no mesmo pedido devolvem os dois; campo desconhecido; `cnpj` e `cpf` juntos; `simples` sem percentual; `mei` com percentual; `regime` fora da lista.
6. **XSD.** Valida os dois exemplos com `xmllint --noout --schema schemas/1.02/DPS_v1.02.xsd`. Sem `xmllint` na máquina, o teste é pulado com aviso. No CI ele é obrigatório: instale `libxml2-utils` e defina `NFSE_EXIGIR_XSD=1`, que troca o aviso por falha.

Guarde os exemplos em `internal/dps/testdata/`. Os dois XMLs foram gerados com `encoding/xml` e validados no XSD 1.02 em 29/12/2026. O `&#xA;` é como o Go escreve a quebra de linha.

## Pronto quando

- [ ] `gofmt -l .`, `go vet ./...` e `go test ./...` passam, com o teste do XSD rodando no CI.
- [ ] Só a biblioteca padrão no `go.mod`.
- [ ] Você sabe explicar por que a ordem dos campos da struct importa, como `omitempty` evita tag vazia e por que o valor não é `float64`.

## PRs sugeridos

1. CNPJ, CPF e Id.
2. Leitura do JSON e validações.
3. XML, exemplos e teste do XSD.
