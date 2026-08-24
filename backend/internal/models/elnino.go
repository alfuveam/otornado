package models

import "time"

// ElNinoIndex armazena medições e anomalias da Temperatura da Superfície do Mar (SST)
type ElNinoIndex struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Date         time.Time `gorm:"uniqueIndex;not null" json:"date"`
	Nino12       float64   `json:"nino12"`       // Região Niño 1+2 (Costa do Peru/Equador)
	Nino3        float64   `json:"nino3"`        // Região Niño 3 (Pacífico Leste)
	Nino34       float64   `json:"nino34"`       // Região Niño 3.4 (Região Principal de Classificação)
	Nino4        float64   `json:"nino4"`        // Região Niño 4 (Pacífico Central/Oeste)
	ONI          float64   `json:"oni"`          // Oceanic Niño Index
	SOI          float64   `json:"soi"`          // Southern Oscillation Index
	Status       string    `gorm:"type:varchar(50);not null" json:"status"` // "El Niño", "La Niña", "Neutro"
	Intensity    string    `gorm:"type:varchar(50)" json:"intensity"`      // "Fraco", "Moderado", "Forte", "Muito Forte", "Neutro"
	Trend        string    `gorm:"type:varchar(50)" json:"trend"`          // "Intensificando", "Estável", "Enfraquecendo"
	Summary      string    `gorm:"type:text" json:"summary"`               // Diagnóstico técnico
	Source       string    `gorm:"type:varchar(100)" json:"source"`        // "NOAA CPC / INMET"
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ElNinoNews armazena notícias e boletins agregados sobre o fenômeno no Brasil
type ElNinoNews struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title"`
	Summary     string    `gorm:"type:text;not null" json:"summary"`
	Content     string    `gorm:"type:text" json:"content"`
	URL         string    `gorm:"type:varchar(500);uniqueIndex" json:"url"`
	Source      string    `gorm:"type:varchar(100);not null" json:"source"` // "INMET", "CPTEC/INPE", "MetSul", "NOAA", "O tornado"
	Category    string    `gorm:"type:varchar(50);not null" json:"category"` // "Alertas", "Agricultura", "Hidrologia", "Clima"
	Region      string    `gorm:"type:varchar(50);default:'Brasil'" json:"region"` // "Brasil", "Sul", "Sudeste", "Centro-Oeste", "Nordeste", "Norte"
	ImageURL    string    `gorm:"type:varchar(500)" json:"imageUrl"`
	PublishedAt time.Time `gorm:"index" json:"publishedAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
