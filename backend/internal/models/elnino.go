package models

import "time"

// ElNinoIndex armazena medições e anomalias da Temperatura da Superfície do Mar (SST)
type ElNinoIndex struct {
	ID        uint      `json:"id"`
	Date      time.Time `json:"date"`
	Nino12    float64   `json:"nino12"`    // Região Niño 1+2 (Costa do Peru/Equador)
	Nino3     float64   `json:"nino3"`     // Região Niño 3 (Pacífico Leste)
	Nino34    float64   `json:"nino34"`    // Região Niño 3.4 (Região Principal de Classificação)
	Nino4     float64   `json:"nino4"`     // Região Niño 4 (Pacífico Central/Oeste)
	ONI       float64   `json:"oni"`       // Oceanic Niño Index
	SOI       float64   `json:"soi"`       // Southern Oscillation Index
	Status    string    `json:"status"`    // "El Niño", "La Niña", "Neutro"
	Intensity string    `json:"intensity"` // "Fraco", "Moderado", "Forte", "Muito Forte", "Neutro"
	Trend     string    `json:"trend"`     // "Intensificando", "Estável", "Enfraquecendo"
	Summary   string    `json:"summary"`   // Diagnóstico técnico
	Source    string    `json:"source"`    // "NOAA CPC / INMET"
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ElNinoNews armazena notícias e boletins agregados sobre o fenômeno no Brasil
type ElNinoNews struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Content     string    `json:"content"`
	URL         string    `json:"url"`
	Source      string    `json:"source"`   // "INMET", "CPTEC/INPE", "MetSul", "NOAA", "O tornado"
	Category    string    `json:"category"` // "Alertas", "Agricultura", "Hidrologia", "Clima"
	Region      string    `json:"region"`   // "Brasil", "Sul", "Sudeste", "Centro-Oeste", "Nordeste", "Norte"
	ImageURL    string    `json:"imageUrl"`
	PublishedAt time.Time `json:"publishedAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
