package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	brasilAPIURL = "https://brasilapi.com.br/api/cep/v1/%s"
	viaCEPURL    = "http://viacep.com.br/ws/%s/json/"
	timeout      = 1 * time.Second
	defaultCEP   = "01153000"
)

type BrasilAPI struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

type ViaCEP struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
}

func main() {
	cep := defaultCEP
	if len(os.Args) > 1 {
		cep = os.Args[1]
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	c1 := make(chan BrasilAPI, 1)
	c2 := make(chan ViaCEP, 1)

	go buscaBrasilAPI(ctx, cep, c1)
	go buscaViaCEP(ctx, cep, c2)

	select {
	case msg := <-c1:
		fmt.Println("API: BrasilAPI")
		fmt.Printf("CEP: %s\nRua: %s\nBairro: %s\nCidade: %s\nUF: %s\n",
			msg.Cep, msg.Street, msg.Neighborhood, msg.City, msg.State)

	case msg := <-c2:
		fmt.Println("API: ViaCEP")
		fmt.Printf("CEP: %s\nRua: %s\nBairro: %s\nCidade: %s\nUF: %s\n",
			msg.Cep, msg.Logradouro, msg.Bairro, msg.Localidade, msg.Uf)

	case <-ctx.Done():
		fmt.Println("Erro: timeout - nenhuma API respondeu em", timeout)
	}
}

func buscaBrasilAPI(ctx context.Context, cep string, ch chan<- BrasilAPI) {
	var data BrasilAPI
	if err := buscaCEP(ctx, fmt.Sprintf(brasilAPIURL, cep), &data); err != nil {
		logErro(ctx, "BrasilAPI", err)
		return
	}
	ch <- data
}

func buscaViaCEP(ctx context.Context, cep string, ch chan<- ViaCEP) {
	var data ViaCEP
	if err := buscaCEP(ctx, fmt.Sprintf(viaCEPURL, cep), &data); err != nil {
		logErro(ctx, "ViaCEP", err)
		return
	}
	if data.Cep == "" {
		logErro(ctx, "ViaCEP", errors.New("CEP não encontrado"))
		return
	}
	ch <- data
}

func buscaCEP(ctx context.Context, url string, data any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(data)
}

func logErro(ctx context.Context, api string, err error) {
	if ctx.Err() != nil {
		return
	}
	log.Printf("erro ao consultar %s: %v", api, err)
}
