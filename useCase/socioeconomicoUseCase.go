package usecase

import (
	"fmt"
	"time"

	"github.com/ribeirocarolina/api-dados-publicos/interfaces"
	"github.com/ribeirocarolina/api-dados-publicos/modelos"
)

type socioeconomicoUseCase struct {
	socioeconomico interfaces.SocioeconomicoRepository
}

func NewSocioeconomicoUseCase(socioeconomico interfaces.SocioeconomicoRepository) interfaces.SocioeconomicoUseCase {
	return &socioeconomicoUseCase{socioeconomico: socioeconomico}

}

func (s *socioeconomicoUseCase) BuscarBolsaFamiliaCidade(idCidade string) ([]modelos.Beneficio, error) {

	var beneficios []modelos.Beneficio

	data, err := time.Parse("200601", "200601")
	if err != nil {
		return beneficios, err
	}

	for i := 0; i < 12; i++ {
		mesAno := data.Format("200601")

		resultado, err := s.socioeconomico.BuscarBolsaFamiliaCidade(mesAno, idCidade)
		if err != nil {
			return beneficios, fmt.Errorf("erro ao buscar %s: %w", mesAno, err)
		}

		beneficios = append(beneficios, resultado)

		// Incrementa 1 mês
		data = data.AddDate(0, 1, 0)
	}

	return beneficios, nil

}
