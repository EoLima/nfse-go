package dps

import (
	"strings"
	"testing"
)

// Números fictícios: só os dígitos verificadores são reais.
//
// Nos inválidos de tamanho e de caractere, os dígitos verificadores foram
// calculados para fechar com o resto do texto. Assim o caso só passa se o
// código checar mesmo o tamanho ou o caractere, e não por sorte no dígito.

// Textos da especificação.
const (
	erroDV     = "dígito verificador inválido"
	erroIguais = "número com todos os dígitos iguais"
)

func TestValidarCNPJ(t *testing.T) {
	validos := map[string]string{
		"só números":               "11222333000181",
		"só números, outra raiz":   "11444777000161",
		"com letras":               "12ABC34501DE35",
		"primeiro dígito, resto 0": "11222333000505",
		"primeiro dígito, resto 1": "11222333001404",
		"segundo dígito, resto 0":  "11222333001900",
		"segundo dígito, resto 1":  "11222333001820",
	}
	for nome, cnpj := range validos {
		t.Run(nome, func(t *testing.T) {
			if err := validarCNPJ(cnpj); err != nil {
				t.Errorf("validarCNPJ(%q) = %v, quero nil", cnpj, err)
			}
		})
	}

	invalidos := []struct {
		nome, cnpj string
		erro       string // vazio: qualquer erro serve
	}{
		{"último dígito trocado", "11222333000182", erroDV},
		{"último dígito trocado, com letras", "12ABC34501DE36", erroDV},
		{"só o primeiro dígito verificador errado", "11222333000190", erroDV},
		{"vazio", "", ""},
		{"13 posições", "1122233300190", ""},
		{"15 posições", "112223330001141", ""},
		{"letra minúscula", "12abc34501de05", ""},
		{"símbolo entre 9 e A na tabela ASCII", "1122233300:100", ""},
		{"letra no dígito verificador", "12ABC34501DE3A", ""},
		{"com máscara", "11.222.333/0001-81", ""},
		{"só zeros", "00000000000000", erroIguais}, // Regra nossa: a conta dos dígitos fecha
	}
	for _, c := range invalidos {
		t.Run(c.nome, func(t *testing.T) {
			conferirErro(t, validarCNPJ(c.cnpj), c.erro)
		})
	}
}

// Anexo I, E0206.
// CONFIRMAR: cálculo sem fonte oficial
func TestValidarCPF(t *testing.T) {
	validos := map[string]string{
		"comum":                    "52998224725",
		"comum, outro número":      "11144477735",
		"os dois dígitos zero":     "10000003700",
		"primeiro dígito, resto 0": "52998200702",
		"primeiro dígito, resto 1": "52998200206",
		"segundo dígito, resto 0":  "52998200540",
		"segundo dígito, resto 1":  "52998200460",
	}
	for nome, cpf := range validos {
		t.Run(nome, func(t *testing.T) {
			if err := validarCPF(cpf); err != nil {
				t.Errorf("validarCPF(%q) = %v, quero nil", cpf, err)
			}
		})
	}

	invalidos := []struct {
		nome, cpf string
		erro      string // vazio: qualquer erro serve
	}{
		{"último dígito trocado", "52998224726", erroDV},
		{"só o primeiro dígito verificador errado", "52998224733", erroDV},
		{"vazio", "", ""},
		{"10 dígitos", "5299822421", ""},
		{"12 dígitos", "529982247170", ""},
		{"letra", "52998224a63", ""},
		{"com máscara", "529.982.247-25", ""},
	}
	for _, c := range invalidos {
		t.Run(c.nome, func(t *testing.T) {
			conferirErro(t, validarCPF(c.cpf), c.erro)
		})
	}

	// Regra nossa: a conta dos dígitos fecha nos dez, por isso a recusa é à parte.
	for _, d := range "0123456789" {
		cpf := strings.Repeat(string(d), 11)
		t.Run("repetido "+cpf, func(t *testing.T) {
			conferirErro(t, validarCPF(cpf), erroIguais)
		})
	}
}

func conferirErro(t *testing.T, err error, quero string) {
	t.Helper()
	if err == nil {
		t.Fatal("quero erro, veio nil")
	}
	if quero != "" && err.Error() != quero {
		t.Errorf("erro = %q, quero %q", err, quero)
	}
}
