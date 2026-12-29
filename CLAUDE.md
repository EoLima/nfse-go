# Emissor de NFS-e nacional em Go

Emissor aberto da NFS-e padrão nacional. Primeiro objetivo: emitir, consultar e cancelar em **produção restrita** (ambiente de testes do governo), leiaute **1.02**. O dono do projeto programa em C# e está aprendendo Go com ele.

## Como trabalhar

- Uma etapa por vez. Leia a especificação em `docs/` antes de escrever código. Se ela não cobre um caso, pergunte.
- Testes primeiro: escreva os testes, mostre que falham, **pare e espere a revisão**. Só depois implemente.
- PRs pequenos, um assunto cada. No fim, explique em até 10 linhas o que mudou e qual ideia de Go aparece ali.
- Nunca altere um teste ou arquivo de `testdata/` só para passar. Se o teste estiver errado, diga por quê e espere.
- Nada de dependência nova sem perguntar.

## Regras fiscais

- Nunca invente campo, código, limite ou regra. A ordem de confiança é: XSD 1.02, Anexo I, Nota Técnica 009, manuais. Blog e biblioteca de terceiros não são fonte.
- Toda validação fiscal cita a origem no comentário, por exemplo `// Anexo I, E0202`.
- Não achou a regra na fonte oficial? Escreva `// CONFIRMAR:` e avise. Não adivinhe.
- Documentos: https://www.gov.br/nfse/pt-br/biblioteca/documentacao-tecnica
- Não copie nem traduza código do rustnf (licença MPL-2.0).

## Segurança

- Nunca grave no repositório certificado (`.pfx`, `.p12`, `.pem`, `.key`), senha ou XML de nota real. Testes usam só dados fictícios.
- Senha do certificado vem de variável de ambiente. Nunca de argumento de linha de comando, nunca em log.
- O padrão é sempre produção restrita. Não envie nada à produção sem pedido explícito.
- Nunca desligue a verificação TLS (`InsecureSkipVerify`).

## Nota duplicada

Se o envio der timeout ou resposta ambígua, **consulte a DPS pelo Id antes de reenviar**. Nunca gere outro número para "tentar de novo".

## Go

- Biblioteca padrão até a etapa 4. Exceções: `goxmldsig` e `etree` (assinatura) e `go-pkcs12` (certificado).
- Erros são valores: devolva com contexto (`fmt.Errorf("montar DPS: %w", err)`). Sem `panic` fora de testes.
- Interface pequena, declarada por quem usa, e só quando houver duas implementações ou um teste que precise dela. Sem camadas de Repository/Service por padrão.
- Dinheiro em centavos (`int64`). Nunca `float64`.
- Função que monta documento não lê relógio, disco nem rede: recebe tudo por parâmetro.
- Nomes de domínio em português, iguais aos do leiaute quando existirem (`DPS`, `Tomador`).
- CNPJ é texto, pode ter letras. Nunca converta para número nem filtre só dígitos.

## Pastas

```
cmd/nfse/            CLI (etapa 4)
internal/dps/        pedido JSON, validação e XML da DPS (etapa 1)
internal/assinatura/ certificado A1 e assinatura (etapa 2)
internal/sefin/      cliente HTTP da Sefin Nacional (etapa 3)
schemas/1.02/        XSDs oficiais, sem alteração
docs/                especificações das etapas
```

Crie cada pasta só quando a etapa chegar.

## Comandos

```
gofmt -l .        # não deve listar nada
go vet ./...
go test ./...
```

Antes de dizer que terminou, rode os três e mostre o resultado.
