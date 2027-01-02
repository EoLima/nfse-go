package dps

import "testing"

// Anexo I, E0004: o Id precisa bater com os campos da DPS.
func TestIdDPS(t *testing.T) {
	casos := []struct {
		nome          string
		municipio     string
		cnpj          string
		serie, numero int64
		quero         string
	}{
		{
			"exemplo MEI", "3550308", "11222333000181", 1, 1,
			"DPS355030821122233300018100001000000000000001",
		},
		{
			"exemplo Simples", "3550308", "11222333000181", 900, 42,
			"DPS355030821122233300018100900000000000000042",
		},
		{
			"CNPJ com letras", "3550308", "12ABC34501DE35", 1, 1,
			"DPS3550308212ABC34501DE3500001000000000000001",
		},
		{
			"maior série e maior número", "3550308", "11222333000181", 49999, 999999999999999,
			"DPS355030821122233300018149999999999999999999",
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if veio := idDPS(c.municipio, c.cnpj, c.serie, c.numero); veio != c.quero {
				t.Errorf("idDPS:\n veio  %s\n quero %s", veio, c.quero)
			}
		})
	}
}
