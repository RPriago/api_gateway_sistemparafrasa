package config

import "os"

func GetGroqApiKey() string {
	// Mengambil nilai dari .env
	return os.Getenv("GROQ_API_KEY") 
}

func GetFastApiURL() string {
	url := os.Getenv("FASTAPI_URL")
	if url == "" {
		return "https://indobert-classifier-297294333473.asia-southeast2.run.app/predict"
	}
	return url
}

func GetGroqApiURL() string {
	return "https://api.groq.com/openai/v1/chat/completions"
}