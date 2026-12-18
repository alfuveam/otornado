package handlers

import (
	"strconv"
	"sync"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"
	elninoservice "otornado-backend/internal/services/elnino"

	"github.com/gofiber/fiber/v2"
)

// GetElNinoStatusHandler retorna o status mais recente do ENOS e histórico
func GetElNinoStatusHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var latestIndex models.ElNinoIndex
	row, err := database.Queries.GetLatestElNinoIndex(ctx)
	if err != nil || row.ID == 0 {
		elninoservice.SeedInitialDataIfNeeded()
		if retry, retryErr := database.Queries.GetLatestElNinoIndex(ctx); retryErr == nil {
			latestIndex = elNinoIndexFromDB(retry)
		}
	} else {
		latestIndex = elNinoIndexFromDB(row)
	}

	rows, _ := database.Queries.ListElNinoIndices(ctx, 12)
	history := make([]models.ElNinoIndex, len(rows))
	for i, r := range rows {
		history[i] = elNinoIndexFromDB(r)
	}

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
	ctx := c.UserContext()
	category := c.Query("category")
	region := c.Query("region")
	limitStr := c.Query("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var catParam, regParam *string
	if category != "" && category != "Todas" {
		catParam = &category
	}
	if region != "" && region != "Todas" {
		regParam = &region
	}

	rows, err := database.Queries.ListElNinoNews(ctx, sqldb.ListElNinoNewsParams{
		Limit:    int32(limit),
		Category: catParam,
		Region:   regParam,
	})
	if err != nil || len(rows) == 0 {
		elninoservice.SeedInitialDataIfNeeded()
		rows, _ = database.Queries.ListElNinoNews(ctx, sqldb.ListElNinoNewsParams{
			Limit: int32(limit),
		})
	}

	news := make([]models.ElNinoNews, len(rows))
	for i, r := range rows {
		news[i] = elNinoNewsFromDB(r)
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
