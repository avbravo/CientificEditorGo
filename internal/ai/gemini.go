package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type GeminiRequest struct {
	APIKey  string `json:"apiKey"`
	Model   string `json:"model"`
	Prompt  string `json:"prompt"`
	Context string `json:"context"`
}

func AskGemini(req GeminiRequest) (string, error) {
	key := strings.TrimSpace(req.APIKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	}
	if key == "" {
		return "", fmt.Errorf("falta configurar GEMINI_API_KEY (ingrésala en el panel Gemini o expórtala en tu entorno)")
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = "gemini-2.5-flash"
	}

	sys := "Eres un coautor y revisor científico de nivel doctoral especializado en revisiones sistemáticas (SLR/Kitchenham, SMS/Petersen, PRISMA 2020) y revistas IEEE/Scopus. Responde en español técnico preciso y estructurado."
	fullPrompt := req.Prompt
	if strings.TrimSpace(req.Context) != "" {
		fullPrompt += "\n\nContexto del manuscrito:\n" + req.Context
	}

	payload := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{{"text": sys}},
		},
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]string{{"text": fullPrompt}},
			},
		},
		"generationConfig": map[string]any{"temperature": 0.35},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, key)
	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("error conectando con Gemini API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("respuesta JSON inválida de Gemini")
	}

	if resp.StatusCode >= 400 {
		if errObj, ok := parsed["error"].(map[string]any); ok {
			if msg, ok := errObj["message"].(string); ok {
				return "", fmt.Errorf("Gemini API (%d): %s", resp.StatusCode, msg)
			}
		}
		return "", fmt.Errorf("Gemini API HTTP %d", resp.StatusCode)
	}

	if cands, ok := parsed["candidates"].([]any); ok && len(cands) > 0 {
		if c0, ok := cands[0].(map[string]any); ok {
			if content, ok := c0["content"].(map[string]any); ok {
				if parts, ok := content["parts"].([]any); ok && len(parts) > 0 {
					if p0, ok := parts[0].(map[string]any); ok {
						if txt, ok := p0["text"].(string); ok {
							return strings.TrimSpace(txt), nil
						}
					}
				}
			}
		}
	}
	return "", fmt.Errorf("Gemini no devolvió texto en la respuesta")
}
