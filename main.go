package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
)

func main() {
	url := "https://api.portaldatransparencia.gov.br/api-de-dados/novo-bolsa-familia-por-municipio?mesAno=201012&codigoIbge=3117702&pagina=1"

	//url := "http://api.portaldatransparencia.gov.br/api-de-dados/orgaos-siafi?pagina=1"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Erro ao criar requisição:", err)
		return
	}

	// Headers
	req.Header.Set("Accept", "application/json")
	req.Header.Set("chave-api-dados", "4e11f9779d6e929765dabad39c85cbf8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Erro ao fazer requisição:", err)
		return
	}
	defer resp.Body.Close()

	// Lendo resposta linha por linha (igual ao BufferedReader)
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		os.Exit(1)
	}
}
