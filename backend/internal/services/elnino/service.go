package elnino

import (
	"bufio"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"

	"github.com/jackc/pgx/v5"
)

func strPtr(s string) *string    { return &s }
func f64Ptr(v float64) *float64  { return &v }
func timePtr(t time.Time) *time.Time { return &t }

// RSS struct para parse de feeds de notícias meteorológicas
type RSSFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Channel RSSChannel `xml:"channel"`
}

type RSSChannel struct {
	Title string    `xml:"title"`
	Items []RSSItem `xml:"item"`
}

type RSSItem struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	PubDate     string    `xml:"pubDate"`
	Category    string    `xml:"category"`
	Source      RSSSource `xml:"source"`
}

type RSSSource struct {
	URL  string `xml:"url,attr"`
	Name string `xml:",chardata"`
}

// StartBackgroundSync inicia a rotina de sincronização periódica (executada na inicialização do servidor)
func StartBackgroundSync() {
	go func() {
		// Executa sincronização inicial após alguns segundos para aguardar banco
		time.Sleep(3 * time.Second)
		SeedInitialDataIfNeeded()
		SyncNOAAIndices()
		SyncNewsFeeds()

		// Ticker a cada 6 horas
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			log.Println("[ElNino Worker] Executando sincronização periódica de dados ENOS...")
			SyncNOAAIndices()
			SyncNewsFeeds()
		}
	}()
}

// SeedInitialDataIfNeeded garante que o banco sincronize com os dados oficiais da NOAA e RSS na inicialização
func SeedInitialDataIfNeeded() {
	ctx := context.Background()
	count, _ := database.Queries.CountElNinoIndices(ctx)
	if count == 0 {
		log.Println("[ElNino Worker] Banco vazio detectado. Baixando série histórica oficial completa da NOAA...")
		SyncNOAAIndices()
	}

	newsCount, _ := database.Queries.CountElNinoNews(ctx)
	if newsCount == 0 {
		log.Println("[ElNino Worker] Baixando notícias em tempo real dos feeds RSS...")
		SyncNewsFeeds()
	}
}

// SyncNOAAIndices busca os índices históricos mensais (sstoi.indices) e os semanais (wksst8110.for) diretamente da NOAA CPC
func SyncNOAAIndices() {
	ctx := context.Background()
	client := http.Client{Timeout: 15 * time.Second}

	// 1. Carrega os valores oficiais mais recentes do índice ONI trimestral da NOAA (oni.ascii.txt)
	oniMap := make(map[string]float64)
	oniURL := "https://www.cpc.ncep.noaa.gov/data/indices/oni.ascii.txt"
	if respOni, err := client.Get(oniURL); err == nil && respOni.StatusCode == http.StatusOK {
		scannerOni := bufio.NewScanner(respOni.Body)
		for scannerOni.Scan() {
			line := strings.TrimSpace(scannerOni.Text())
			fields := strings.Fields(line)
			// Linhas no formato: SEAS YR TOTAL ANOM (ex: MJJ 2026 29.02 1.39)
			if len(fields) >= 4 {
				seas := fields[0]
				yearStr := fields[1]
				anomStr := fields[3]
				if anom, err := strconv.ParseFloat(anomStr, 64); err == nil {
					month := seasToCenterMonth(seas)
					if month > 0 {
						key := fmt.Sprintf("%s-%02d", yearStr, month)
						oniMap[key] = anom
					}
				}
			}
		}
		respOni.Body.Close()
	}

	// 2. Sincroniza série mensal consolidada da NOAA (sstoi.indices)
	monthlyURL := "https://www.cpc.ncep.noaa.gov/data/indices/sstoi.indices"
	resp, err := client.Get(monthlyURL)
	if err == nil && resp.StatusCode == http.StatusOK {
		scanner := bufio.NewScanner(resp.Body)
		var lines []string
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				lines = append(lines, line)
			}
		}
		resp.Body.Close()

		// Pula a primeira linha de cabeçalho e processa os últimos 24 meses
		startIdx := 1
		if len(lines) > 25 {
			startIdx = len(lines) - 24
		}

		for i := startIdx; i < len(lines); i++ {
			fields := strings.Fields(lines[i])
			if len(fields) >= 10 {
				year, _ := strconv.Atoi(fields[0])
				month, _ := strconv.Atoi(fields[1])
				if year > 1980 && month >= 1 && month <= 12 {
					date := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)

					nino12Anom, _ := strconv.ParseFloat(fields[3], 64)
					nino3Anom, _ := strconv.ParseFloat(fields[5], 64)
					nino4Anom, _ := strconv.ParseFloat(fields[7], 64)
					nino34Anom, _ := strconv.ParseFloat(fields[9], 64)

					// Busca o ONI trimestral oficial da NOAA para o mês, senão usa nino34
					key := fmt.Sprintf("%d-%02d", year, month)
					oniVal := nino34Anom
					if val, ok := oniMap[key]; ok {
						oniVal = val
					}

					status, intensity := computeENSOStatus(nino34Anom)
					summary := fmt.Sprintf("Medição mensal oficial da NOAA CPC. Anomalia SST na região Niño 3.4: %+.2f°C (%s %s) | ONI: %+.2f°C.", nino34Anom, status, intensity, oniVal)

					existing, err := database.Queries.GetElNinoIndexByDate(ctx, date)
					if errors.Is(err, pgx.ErrNoRows) {
						_, _ = database.Queries.CreateElNinoIndex(ctx, sqldb.CreateElNinoIndexParams{
							Date:      date,
							Nino12:    f64Ptr(nino12Anom),
							Nino3:     f64Ptr(nino3Anom),
							Nino34:    f64Ptr(nino34Anom),
							Nino4:     f64Ptr(nino4Anom),
							Oni:       f64Ptr(oniVal),
							Soi:       f64Ptr(0),
							Status:    status,
							Intensity: strPtr(intensity),
							Trend:     strPtr("Consolidado"),
							Summary:   strPtr(summary),
							Source:    strPtr("NOAA CPC (sstoi.indices / oni.ascii)"),
						})
					} else if err == nil {
						_ = database.Queries.UpdateElNinoIndexONI(ctx, sqldb.UpdateElNinoIndexONIParams{
							ID:  existing.ID,
							Oni: f64Ptr(oniVal),
						})
					}
				}
			}
		}
		log.Println("[ElNino Worker] Série mensal oficial da NOAA (sstoi.indices / oni.ascii) sincronizada com sucesso.")
	}

	// 2. Sincroniza a medição semanal mais recente da NOAA (wksst8110.for)
	weeklyURL := "https://www.cpc.ncep.noaa.gov/data/indices/wksst8110.for"
	respWeekly, err := client.Get(weeklyURL)
	if err == nil && respWeekly.StatusCode == http.StatusOK {
		scanner := bufio.NewScanner(respWeekly.Body)
		var lines []string
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				lines = append(lines, line)
			}
		}
		respWeekly.Body.Close()

		if len(lines) > 4 {
			lastLine := lines[len(lines)-1]
			fields := strings.Fields(lastLine)
			if len(fields) >= 9 {
				dateStr := fields[0]
				date, err := time.Parse("02Jan2006", strings.ToUpper(dateStr))
				if err != nil {
					date = time.Now().UTC()
				}

				nino12Anom, _ := strconv.ParseFloat(fields[2], 64)
				nino3Anom, _ := strconv.ParseFloat(fields[4], 64)
				nino34Anom, _ := strconv.ParseFloat(fields[6], 64)
				var nino4Anom float64
				if len(fields) >= 9 {
					nino4Anom, _ = strconv.ParseFloat(fields[8], 64)
				}

				status, intensity := computeENSOStatus(nino34Anom)
				summary := fmt.Sprintf("Medição semanal em tempo real da NOAA CPC. Anomalia na região Niño 3.4: %+.2f°C (%s %s).", nino34Anom, status, intensity)

				if _, err := database.Queries.GetElNinoIndexByDate(ctx, date); errors.Is(err, pgx.ErrNoRows) {
					_, _ = database.Queries.CreateElNinoIndex(ctx, sqldb.CreateElNinoIndexParams{
						Date:      date,
						Nino12:    f64Ptr(nino12Anom),
						Nino3:     f64Ptr(nino3Anom),
						Nino34:    f64Ptr(nino34Anom),
						Nino4:     f64Ptr(nino4Anom),
						Oni:       f64Ptr(nino34Anom),
						Soi:       f64Ptr(0),
						Status:    status,
						Intensity: strPtr(intensity),
						Trend:     strPtr("Semanal Ativo"),
						Summary:   strPtr(summary),
						Source:    strPtr("NOAA CPC (wksst8110.for)"),
					})
					log.Printf("[ElNino Worker] Índice semanal em tempo real da NOAA gravado para %s (Niño 3.4: %+.2f°C)", date.Format("02/01/2006"), nino34Anom)
				}
			}
		}
	}
}

// computeENSOStatus calcula a fase e intensidade segundo os critérios internacionais oficiais da NOAA / OMM
func computeENSOStatus(nino34 float64) (string, string) {
	if nino34 >= 0.5 {
		if nino34 >= 2.0 {
			return "El Niño", "Muito Forte"
		} else if nino34 >= 1.5 {
			return "El Niño", "Forte"
		} else if nino34 >= 1.0 {
			return "El Niño", "Moderado"
		}
		return "El Niño", "Fraco"
	} else if nino34 <= -0.5 {
		if nino34 <= -2.0 {
			return "La Niña", "Muito Forte"
		} else if nino34 <= -1.5 {
			return "La Niña", "Forte"
		} else if nino34 <= -1.0 {
			return "La Niña", "Moderado"
		}
		return "La Niña", "Fraco"
	}
	return "Neutro", "Neutro"
}

// SyncNewsFeeds consome feeds RSS e adiciona notícias relevantes em tempo real ao banco
func SyncNewsFeeds() {
	ctx := context.Background()
	feedURLs := []struct {
		URL           string
		DefaultSource string
	}{
		{URL: "https://news.google.com/rss/search?q=el+nino+brasil+meteorologia&hl=pt-BR&gl=BR&ceid=BR:pt-419", DefaultSource: "Notícias Meteorológicas"},
		{URL: "https://news.google.com/rss/search?q=el+nino+chuva+seca+brasil&hl=pt-BR&gl=BR&ceid=BR:pt-419", DefaultSource: "Notícias Climáticas"},
		{URL: "https://news.google.com/rss/search?q=el+nino+agricultura+brasil&hl=pt-BR&gl=BR&ceid=BR:pt-419", DefaultSource: "Agrometeorologia"},
		{URL: "https://www.climate.gov/taxonomy/term/61/feed", DefaultSource: "NOAA Climate.gov"},
	}

	client := http.Client{Timeout: 15 * time.Second}

	for _, target := range feedURLs {
		req, err := http.NewRequest("GET", target.URL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; OTornado-Bot/1.0; +https://otornado.com.br)")

		resp, err := client.Do(req)
		if err != nil {
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}

		var feed RSSFeed
		if err := xml.Unmarshal(body, &feed); err == nil {
			for _, item := range feed.Channel.Items {
				link := strings.TrimSpace(item.Link)
				if link == "" {
					continue
				}

				title := cleanHTMLString(item.Title)
				if title == "" {
					continue
				}

				sourceName := target.DefaultSource
				if strings.TrimSpace(item.Source.Name) != "" {
					sourceName = strings.TrimSpace(item.Source.Name)
				}

				// Extrair fonte do título se terminar com " - NomeDaFonte"
				if strings.Contains(title, " - ") {
					parts := strings.Split(title, " - ")
					if len(parts) >= 2 && sourceName == target.DefaultSource {
						sourceName = strings.TrimSpace(parts[len(parts)-1])
						title = strings.TrimSpace(strings.Join(parts[:len(parts)-1], " - "))
					}
				}

				desc := cleanHTMLString(item.Description)
				if len(desc) > 300 {
					desc = desc[:300] + "..."
				}
				if desc == "" {
					desc = title
				}

				// Classificar Categoria
				category := classifyCategory(title + " " + desc)

				// Classificar Região
				region := classifyRegion(title + " " + desc)

				pubDate := parseRSSDate(item.PubDate)

				if _, err := database.Queries.GetElNinoNewsByURL(ctx, strPtr(link)); errors.Is(err, pgx.ErrNoRows) {
					_, _ = database.Queries.CreateElNinoNews(ctx, sqldb.CreateElNinoNewsParams{
						Title:       title,
						Summary:     desc,
						Content:     strPtr(desc),
						Url:         strPtr(link),
						Source:      sourceName,
						Category:    category,
						Region:      strPtr(region),
						ImageUrl:    strPtr(""),
						PublishedAt: timePtr(pubDate),
					})
					log.Printf("[ElNino Worker] Nova notícia RSS gravada: %s (Fonte: %s)", title, sourceName)
				}
			}
		}
	}
}

// cleanHTMLString remove tags HTML simples de resumos de feeds RSS
func cleanHTMLString(input string) string {
	// Remove tags básicas
	var output strings.Builder
	inTag := false
	for _, r := range input {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			output.WriteRune(r)
		}
	}
	res := strings.ReplaceAll(output.String(), "&nbsp;", " ")
	res = strings.ReplaceAll(res, "&amp;", "&")
	res = strings.ReplaceAll(res, "&quot;", "\"")
	res = strings.ReplaceAll(res, "&#39;", "'")
	return strings.TrimSpace(res)
}

func classifyCategory(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "temporal") || strings.Contains(lower, "chuva") || strings.Contains(lower, "alerta") ||
		strings.Contains(lower, "inunda") || strings.Contains(lower, "enchente") || strings.Contains(lower, "tornado") ||
		strings.Contains(lower, "vendaval") || strings.Contains(lower, "granizo") || strings.Contains(lower, "ciclone") {
		return "Alertas"
	}
	if strings.Contains(lower, "safra") || strings.Contains(lower, "agricult") || strings.Contains(lower, "agro") ||
		strings.Contains(lower, "soja") || strings.Contains(lower, "milho") || strings.Contains(lower, "café") ||
		strings.Contains(lower, "lavoura") || strings.Contains(lower, "produção agrícola") {
		return "Agricultura"
	}
	if strings.Contains(lower, "seca") || strings.Contains(lower, "estiagem") || strings.Contains(lower, "reservat") ||
		strings.Contains(lower, "hidro") || strings.Contains(lower, "rio") || strings.Contains(lower, "bacia") ||
		strings.Contains(lower, "açude") || strings.Contains(lower, "vazante") {
		return "Hidrologia"
	}
	return "Clima"
}

func classifyRegion(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "sul") || strings.Contains(lower, " rs") || strings.Contains(lower, " sc") ||
		strings.Contains(lower, " pr") || strings.Contains(lower, "rio grande do sul") || strings.Contains(lower, "santa catarina") ||
		strings.Contains(lower, "paraná") || strings.Contains(lower, "porto alegre") || strings.Contains(lower, "curitiba") {
		return "Sul"
	}
	if strings.Contains(lower, "sudeste") || strings.Contains(lower, " sp") || strings.Contains(lower, " rj") ||
		strings.Contains(lower, " mg") || strings.Contains(lower, "são paulo") || strings.Contains(lower, "rio de janeiro") ||
		strings.Contains(lower, "minas gerais") {
		return "Sudeste"
	}
	if strings.Contains(lower, "centro-oeste") || strings.Contains(lower, " mt") || strings.Contains(lower, " ms") ||
		strings.Contains(lower, " go") || strings.Contains(lower, "mato grosso") || strings.Contains(lower, "goiás") ||
		strings.Contains(lower, "pantanal") || strings.Contains(lower, "cerrado") {
		return "Centro-Oeste"
	}
	if strings.Contains(lower, "nordeste") || strings.Contains(lower, "semiárido") || strings.Contains(lower, "bahia") ||
		strings.Contains(lower, "ceará") || strings.Contains(lower, "pernambuco") {
		return "Nordeste"
	}
	if strings.Contains(lower, "norte") || strings.Contains(lower, "amazôn") || strings.Contains(lower, "pará") ||
		strings.Contains(lower, "amazonas") || strings.Contains(lower, "acre") || strings.Contains(lower, "rondônia") {
		return "Norte"
	}
	return "Brasil"
}

func parseRSSDate(pubDateStr string) time.Time {
	formats := []string{
		time.RFC1123,
		time.RFC1123Z,
		"Mon, 02 Jan 2006 15:04:05 -0700",
		"02 Jan 2006 15:04:05 GMT",
		"2006-01-02T15:04:05Z",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, pubDateStr); err == nil {
			return t
		}
	}
	return time.Now()
}

func seasToCenterMonth(seas string) int {
	switch strings.ToUpper(strings.TrimSpace(seas)) {
	case "DJF":
		return 1
	case "JFM":
		return 2
	case "FMA":
		return 3
	case "MAM":
		return 4
	case "AMJ":
		return 5
	case "MJJ":
		return 6
	case "JJA":
		return 7
	case "JAS":
		return 8
	case "ASO":
		return 9
	case "SON":
		return 10
	case "OND":
		return 11
	case "NDJ":
		return 12
	default:
		return 0
	}
}
