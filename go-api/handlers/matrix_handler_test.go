package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestProcessMatrixIntegration(t *testing.T) {
	// Simular la API Node.js.
	nodeServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("Método incorrecto: %s", r.Method)
			}

			var request map[string][][]float64

			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("Error leyendo petición: %v", err)
			}

			if request["q"] == nil || request["r"] == nil {
				t.Error("No se recibieron las matrices Q y R")
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(map[string]interface{}{
				"message": "Estadísticas calculadas correctamente",
				"results": map[string]interface{}{
					"q_statistics": map[string]interface{}{
						"maximum": 1,
						"minimum": -1,
						"average": 0,
						"sum":     0,
						"isDiagonal": false,
					},
					"r_statistics": map[string]interface{}{
						"maximum": 4,
						"minimum": 0,
						"average": 2,
						"sum":     9,
						"isDiagonal": false,
					},
				},
			})
		},
	))

	defer nodeServer.Close()

	t.Setenv("NODE_API_URL", nodeServer.URL)

	app := fiber.New()
	app.Post("/matrix", ProcessMatrix)

	body := `{
		"matrix": [
			[1, 2, 3],
			[4, 5, 6]
		]
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/matrix",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Error ejecutando petición: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Esperado HTTP 200, obtenido %d", resp.StatusCode)
	}

	var result map[string]interface{}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Error leyendo respuesta: %v", err)
	}

	if result["statistics"] == nil {
		t.Fatal("No se recibieron las estadísticas de Node.js")
	}

	if result["qMatrix"] == nil || result["rMatrix"] == nil {
		t.Fatal("No se recibieron las matrices Q y R")
	}
}

func TestProcessMatrixInvalidInput(t *testing.T) {
	app := fiber.New()
	app.Post("/matrix", ProcessMatrix)

	body := `{"matrix": [[1, 2], [3]]}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/matrix",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Esperado HTTP 400, obtenido %d", resp.StatusCode)
	}
}

func TestProcessMatrixNodeUnavailable(t *testing.T) {
	t.Setenv("NODE_API_URL", "http://127.0.0.1:1")

	app := fiber.New()
	app.Post("/matrix", ProcessMatrix)

	body := `{"matrix": [[1, 2], [3, 4]]}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/matrix",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("Esperado HTTP 502, obtenido %d", resp.StatusCode)
	}
}
