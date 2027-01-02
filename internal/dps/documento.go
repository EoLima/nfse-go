package dps

import (
	"errors"
	"strings"
)

var (
	errDigitoVerificador = errors.New("dígito verificador inválido")
	errDigitosIguais     = errors.New("número com todos os dígitos iguais")
)

// validarCNPJ aceita o CNPJ sem máscara, só com números ou com letras maiúsculas.
//
// XSD; Anexo I, E0080 e E0188
func validarCNPJ(cnpj string) error {
	for _, c := range cnpj {
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return errors.New("use só números e letras maiúsculas, sem máscara")
		}
	}
	if len(cnpj) != 14 {
		return errors.New("deve ter 14 posições")
	}
	// Regra nossa: a conta dos dígitos fecha com tudo zero.
	if cnpj == "00000000000000" {
		return errDigitosIguais
	}
	return conferirDigitos(cnpj, 9)
}

// validarCPF aceita o CPF sem máscara.
//
// Anexo I, E0206
func validarCPF(cpf string) error {
	for _, c := range cpf {
		if c < '0' || c > '9' {
			return errors.New("use só números, sem máscara")
		}
	}
	if len(cpf) != 11 {
		return errors.New("deve ter 11 dígitos")
	}
	// Regra nossa: a conta dos dígitos fecha nos dez CPFs de dígitos iguais.
	if strings.Count(cpf, cpf[:1]) == len(cpf) {
		return errDigitosIguais
	}
	// CONFIRMAR: cálculo sem fonte oficial
	// O maior peso usado é 11 (segundo dígito), então ele nunca recomeça.
	return conferirDigitos(cpf, 11)
}

// conferirDigitos recalcula os dois últimos caracteres de numero.
// O segundo dígito verificador inclui o primeiro na conta.
func conferirDigitos(numero string, pesoMaximo int) error {
	n := len(numero)
	if numero[n-2] != digitoVerificador(numero[:n-2], pesoMaximo) ||
		numero[n-1] != digitoVerificador(numero[:n-1], pesoMaximo) {
		return errDigitoVerificador
	}
	return nil
}

// digitoVerificador faz o módulo 11 de base. Os pesos começam em 2, da direita
// para a esquerda, e voltam a 2 depois de pesoMaximo. Cada caractere vale o
// código ASCII menos 48, o que serve para números e letras.
func digitoVerificador(base string, pesoMaximo int) byte {
	soma, peso := 0, 2
	for i := len(base) - 1; i >= 0; i-- {
		soma += int(base[i]-'0') * peso
		peso++
		if peso > pesoMaximo {
			peso = 2
		}
	}
	resto := soma % 11
	if resto < 2 {
		return '0'
	}
	return '0' + byte(11-resto)
}
