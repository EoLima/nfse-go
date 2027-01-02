package dps

import "fmt"

// idDPS monta o Id de 45 posições da DPS de um prestador com CNPJ.
// Recebe dados já validados: não confere tamanhos nem faixas.
//
// Anexo I, E0004: o Id precisa bater com os campos da DPS.
func idDPS(municipio, cnpj string, serie, numero int64) string {
	const inscricaoCNPJ = "2"
	return fmt.Sprintf("DPS%s%s%s%05d%015d", municipio, inscricaoCNPJ, cnpj, serie, numero)
}
