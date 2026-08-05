package models

// Request & Response untuk Ekstensi Chrome
type RequestPayload struct {
	Text string `json:"text"`
}

type ResponsePayload struct {
	OriginalText string `json:"original_text"`
	IsToxic      bool   `json:"is_toxic"`
	PoliteText   string `json:"polite_text,omitempty"`
}

// Request & Response untuk FastAPI (IndoBERT)
type FastApiRequest struct {
	Teks string `json:"teks"`
}

type FastApiResponse struct {
	Label int `json:"label"` // 0 = Aman, 1 = Toksik (Sesuaikan dengan output modelmu)
}