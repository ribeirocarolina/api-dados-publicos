package modelos

type Beneficio struct {
	ID                     int       `json:"id"`
	DataReferencia         string    `json:"dataReferencia"`
	Municipio              Municipio `json:"municipio"`
	Tipo                   Tipo      `json:"tipo"`
	Valor                  float64   `json:"valor"`
	QuantidadeBeneficiados int       `json:"quantidadeBeneficiados"`
}

type Municipio struct {
	CodigoIBGE   string `json:"codigoIBGE"`
	NomeIBGE     string `json:"nomeIBGE"`
	CodigoRegiao string `json:"codigoRegiao"`
	NomeRegiao   string `json:"nomeRegiao"`
	Pais         string `json:"pais"`
	UF           UF     `json:"uf"`
}

type UF struct {
	Sigla string `json:"sigla"`
	Nome  string `json:"nome"`
}

type Tipo struct {
	ID                 int    `json:"id"`
	Descricao          string `json:"descricao"`
	DescricaoDetalhada string `json:"descricaoDetalhada"`
}
