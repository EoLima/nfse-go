# nfse-go

Emissor aberto de **NFS-e padrão nacional**, escrito em Go. [English](README.en.md)

> **Em desenvolvimento.** Ainda não emite nota. A tabela abaixo mostra o que já funciona.

## A ideia

Baixar um arquivo, apontar o certificado e emitir nota, a partir de qualquer linguagem.

- **Um executável só.** Sem instalar runtime, banco ou dependências para usar a linha de comando.
- **JSON simples na entrada.** O programa cuida do XML, da assinatura e do envio.
- **Sem nota duplicada.** Se o envio cair no meio, ele consulta antes de tentar de novo.
- **Erros que ajudam.** Todos os problemas do pedido de uma vez, com o campo e a regra oficial.
- **Seguro por padrão.** Começa no ambiente de testes do governo e nunca grava a senha do certificado.

Esses são os objetivos do projeto. O que já existe está aqui:

| Recurso | Situação |
|---|---|
| XML da DPS (leiaute 1.02) para MEI e Simples Nacional | Próximo passo |
| Assinatura com certificado A1 | Planejado |
| Emitir, consultar e cancelar em produção restrita | Planejado |
| Linha de comando | Planejado |
| IBS/CBS para o Simples Nacional | Planejado |
| API HTTP com fila | Planejado |
| DANFSe em PDF e servidor MCP | Planejado |

## Para quem é

Para quem precisa emitir NFS-e nacional a partir de um sistema próprio e quer rodar isso na própria máquina. A primeira versão atende MEI e empresas do Simples, sem retenção de ISSQN.

Não atende NF-e, NFC-e nem os sistemas próprios de cada prefeitura.

## Desenvolvimento

Precisa de [Go](https://go.dev/dl/) 1.27 ou mais novo.

```
git clone https://github.com/EoLima/nfse-go
cd nfse-go
go test ./...
```

- [Como contribuir](CONTRIBUTING.md)
- [Especificação da etapa 1](docs/etapa-1-dps-xml.md)
- [Segurança](SECURITY.md)
- [Documentação oficial da NFS-e](https://www.gov.br/nfse/pt-br/biblioteca/documentacao-tecnica)

## Aviso

Projeto independente, sem vínculo com a Receita Federal ou o Comitê Gestor da NFS-e. Não substitui a orientação de um contador. É desenvolvido com ajuda de IA, com revisão humana e testes contra o esquema oficial.

## Licença

[MIT](LICENSE)
