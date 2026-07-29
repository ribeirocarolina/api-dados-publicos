package interfaces

import "github.com/ribeirocarolina/api-dados-publicos/modelos"

type SocioeconomicoUseCase interface {
	BuscarBolsaFamiliaCidade(idCidade string) ([]modelos.Beneficio, error)
}
