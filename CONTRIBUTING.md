# Como contribuir

Relatos de erro, dúvidas e PRs são bem-vindos, em português ou inglês.

## Antes de começar

Para mudança grande, abra uma issue primeiro. Para correção pequena, mande o PR direto.

## Regras do código

1. Escreva o teste antes. Todo comportamento novo vem com teste.
2. Regra fiscal cita a fonte oficial no comentário, por exemplo `// Anexo I, E0202`. Blog não é fonte.
3. Um assunto por PR.
4. Dependência nova precisa ser discutida antes.
5. Não copie código de projeto com licença incompatível.

Rode antes de enviar:

```
gofmt -l .
go vet ./...
go test ./...
```

O primeiro comando não deve listar nenhum arquivo.

## Dados fiscais

Nunca envie certificado, senha ou XML de nota real em issue, PR ou teste. Troque CNPJ, CPF, nomes, endereços e chaves de acesso por dados fictícios.

## IA

Pode usar. Você responde pelo que envia: entenda o código e confira as regras fiscais na fonte oficial. O [CLAUDE.md](CLAUDE.md) traz as instruções do projeto para agentes.
