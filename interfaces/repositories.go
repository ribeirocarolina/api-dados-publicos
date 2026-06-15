package interfaces

import "github.com/ribeirocarolina/api-dados-publicos/modelos"

type SocioeconomicoRepository interface {
	BuscarBolsaFamiliaCidade(idCidade string, data string) (beneficioCidade modelos.Beneficio, err error)
}
