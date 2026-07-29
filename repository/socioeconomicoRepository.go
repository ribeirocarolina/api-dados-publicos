package repository

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ribeirocarolina/api-dados-publicos/interfaces"
	"github.com/ribeirocarolina/api-dados-publicos/modelos"
)

type socioeconomicoRepository struct {
	client *http.Client
}

func NewsocioeconomicoRepository(client *http.Client) interfaces.SocioeconomicoRepository {
	return &socioeconomicoRepository{client: &http.Client{Timeout: 30 * time.Second}}

}

func (s *socioeconomicoRepository) BuscarBolsaFamiliaCidade(idCidade string, data string) (beneficioCidade modelos.Beneficio, err error) {

	url := "https://api.portaldatransparencia.gov.br/api-de-dados/novo-bolsa-familia-por-municipio?mesAno=201012&codigoIbge=3117702&pagina=1"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		fmt.Errorf("erro ao criar requisição: %w", err)
		return beneficioCidade, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("chave-api-dados", "SUA_CHAVE_API")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return beneficioCidade, fmt.Errorf("erro ao fazer requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return beneficioCidade, fmt.Errorf("erro na API: %s", resp.Status)
	}

	err = json.NewDecoder(resp.Body).Decode(&beneficioCidade)
	if err != nil {
		return beneficioCidade, fmt.Errorf("erro ao converter JSON: %w", err)
	}

	return beneficioCidade, nil
}
