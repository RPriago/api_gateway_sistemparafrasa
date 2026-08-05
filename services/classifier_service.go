package services

import (
	"api-gateway-skripsi/config"
	"api-gateway-skripsi/models"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func CheckToxicity(text string) (models.FastApiResponse, error) {
	var fastApiData models.FastApiResponse

	payload := models.FastApiRequest{Teks: text}
	reqBody, _ := json.Marshal(payload)

	resp, err := http.Post(config.GetFastApiURL(), "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return fastApiData, fmt.Errorf("gagal menghubungi FastAPI: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fastApiData, fmt.Errorf("fastAPI merespons dengan status: %d", resp.StatusCode)
	}

	body, _ := ioutil.ReadAll(resp.Body)
	err = json.Unmarshal(body, &fastApiData)

	return fastApiData, err
}