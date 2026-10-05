package handlers

import (
	"strconv"
	"sync"
	"time"

	"otornado-backend/internal/database"
	"otornado-backend/internal/models"
	elninoservice "otornado-backend/internal/services/elnino"

	"github.com/gofiber/fiber/v2"
)

// GetElNinoStatusHandler retorna o status mais recente do ENOS e histórico
func GetElNinoStatusHandler(c *fiber.Ctx) error {
	var latestIndex models.ElNinoIndex
	if err := database.DB.Order("date DESC").First(&latestIndex).Error; err != nil || latestIndex.ID == 0 {
		elninoservice.SeedInitialDataIfNeeded()
		database.DB.Order("date DESC").First(&latestIndex)
	}

	var history []models.ElNinoIndex
	database.DB.Order("date DESC").Limit(12).Find(&history)

	// Inverter histórico para ordem cronológica (antigo -> recente)
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}

	return c.JSON(fiber.Map{
		"current": latestIndex,
		"history": history,
	})
}

// GetElNinoNewsHandler retorna as notícias do El Niño cadastradas no banco
func GetElNinoNewsHandler(c *fiber.Ctx) error {
	category := c.Query("category")
	region := c.Query("region")
	limitStr := c.Query("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	query := database.DB.Model(&models.ElNinoNews{}).Order("published_at DESC")

	if category != "" && category != "Todas" {
		query = query.Where("category = ?", category)
	}
	if region != "" && region != "Todas" {
		query = query.Where("region = ? OR region = 'Brasil'", region)
	}

	var news []models.ElNinoNews
	if err := query.Limit(limit).Find(&news).Error; err != nil || len(news) == 0 {
		elninoservice.SeedInitialDataIfNeeded()
		database.DB.Model(&models.ElNinoNews{}).Order("published_at DESC").Limit(limit).Find(&news)
	}

	return c.JSON(news)
}

const manualSyncCooldown = 10 * time.Minute

var (
	syncMu         sync.Mutex
	lastManualSync time.Time
)

// SyncElNinoHandler permite forçar a sincronização dos dados da NOAA e feeds
func SyncElNinoHandler(c *fiber.Ctx) error {
	// Rota pública: sem o limite, qualquer um dispararia NOAA + feeds em loop.
	syncMu.Lock()
	if time.Since(lastManualSync) < manualSyncCooldown {
		syncMu.Unlock()
		return c.JSON(fiber.Map{"message": "Dados sincronizados recentemente"})
	}
	lastManualSync = time.Now()
	syncMu.Unlock()

	go func() {
		elninoservice.SyncNOAAIndices()
		elninoservice.SyncNewsFeeds()
	}()

	return c.JSON(fiber.Map{
		"message": "Sincronização iniciada em segundo plano",
	})
}
