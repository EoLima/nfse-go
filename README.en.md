# nfse-go

Open-source issuer for Brazil's **national electronic service invoice (NFS-e)**, written in Go. [Português](README.md)

> **Work in progress.** It cannot issue invoices yet.

The goal: download one file, point it at your digital certificate, and issue invoices from any language.

- **Single binary.** No runtime, database or dependencies needed for the command line.
- **Simple JSON in.** The program handles the XML, the signature and the submission.
- **No duplicate invoices.** If a submission is interrupted, it checks before retrying.
- **Safe by default.** It starts on the government's test environment and never stores the certificate password.

These are goals. See the [Portuguese README](README.md) for the current status of each feature. The first version targets sole proprietors (MEI) and small businesses under Simples Nacional.

Requires Go 1.27 or newer: `go test ./...`

Independent project, not affiliated with the Brazilian government. Built with AI assistance and human review.

Licensed under [MIT](LICENSE).
