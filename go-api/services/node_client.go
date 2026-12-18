package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

type NodeRequest struct{
	Q [][]float64 `json:"q"`
	R [][]float64 `json:"r"`
}

type NodeResponse struct {
	Message string `json:"message"`
	Results struct{
		QStatistics map[string]interface{} `json:"q_statistics"`
		RStatistics map[string]interface{} `json:"r_statistics"`
	} `json:"results"`
}

func SendMatricesToNode(q, r [][]float64) (*NodeResponse, error){
	requestBody := NodeRequest{
		Q:q,
		R:r,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil{
		return nil, err
	}

	nodeURL := os.Getenv("NODE_API_URL")
	if nodeURL == ""{
		nodeURL = "http://localhost:3001"
	}

	req, err:= http.NewRequest(
		http.MethodPost,
		nodeURL+"/statistics",
		bytes.NewBuffer(jsonData),
	)

	if err != nil{
		return nil, err
	}

	serviceToken := os.Getenv("NODE_SERVICE_TOKEN")
	if serviceToken == "" {
		return nil, errors.New("NODE_SERVICE_TOKEN no está configurado")
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Token", serviceToken)

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err:= client.Do(req)
	if err != nil{
		return nil, fmt.Errorf("Error comunicándose con api node: %w", err)
	}

	var result NodeResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil{
		return nil, err
	}

	return &result, nil
}