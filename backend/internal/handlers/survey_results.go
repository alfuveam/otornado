package handlers

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

type SurveyResultOption struct {
	Label   string  `json:"label"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}
type SurveyResultQuestion struct {
	ID       string               `json:"id"`
	Label    string               `json:"label"`
	Type     string               `json:"type"`
	Answered int                  `json:"answered"`
	Missing  int                  `json:"missing"`
	Invalid  int                  `json:"invalid"`
	Options  []SurveyResultOption `json:"options"`
}
type SurveyResultVersion struct {
	Version      string `json:"version"`
	Title        string `json:"title"`
	Participants int    `json:"participants"`
	Submitted    int    `json:"submitted"`
	Current      bool   `json:"current"`
}
type SurveyResultDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
type SurveyResults struct {
	SurveyID          string                 `json:"surveyId"`
	Title             string                 `json:"title"`
	Version           string                 `json:"version"`
	Versions          []SurveyResultVersion  `json:"versions"`
	GeneratedAt       time.Time              `json:"generatedAt"`
	Participants      int                    `json:"participants"`
	Consented         int                    `json:"consented"`
	Submitted         int                    `json:"submitted"`
	CompletionPercent float64                `json:"completionPercent"`
	DurationSample    int                    `json:"durationSample"`
	MeanSeconds       float64                `json:"meanSeconds"`
	MedianSeconds     float64                `json:"medianSeconds"`
	Questions         []SurveyResultQuestion `json:"questions"`
	Daily             []SurveyResultDay      `json:"daily"`
}

func GetSurveyResults(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var survey models.SurveyAccess
	var participants []models.SurveyParticipant
	err := database.WithTxOptions(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(q *sqldb.Queries) error {
		sRow, err := q.GetSurveyAccessByID(ctx, c.Params("id"))
		if err != nil {
			return err
		}
		survey = surveyAccessFromDB(sRow)
		// No browser credentials, fingerprints or telemetry payloads are needed for these aggregates.
		pRows, err := q.ListSurveyParticipantsForResults(ctx, strPtr(survey.ID))
		if err != nil {
			return err
		}
		participants = make([]models.SurveyParticipant, len(pRows))
		for i, row := range pRows {
			participants[i] = models.SurveyParticipant{
				Version:     strVal(row.Version),
				Definition:  string(row.Definition),
				Answers:     string(row.Answers),
				ConsentedAt: row.ConsentedAt,
				SubmittedAt: row.SubmittedAt,
			}
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if err != nil {
		return fiber.NewError(500, "Não foi possível calcular os resultados.")
	}
	result, err := buildSurveyResults(survey, participants, c.Query("version"))
	if err != nil {
		return fiber.NewError(400, "Versão inexistente ou dados do questionário inválidos.")
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(result)
}

func buildSurveyResults(survey models.SurveyAccess, participants []models.SurveyParticipant, version string) (SurveyResults, error) {
	if version == "" {
		version = survey.Version
	}
	result := SurveyResults{SurveyID: survey.ID, Version: version, GeneratedAt: time.Now().UTC(), Versions: []SurveyResultVersion{}, Questions: []SurveyResultQuestion{}, Daily: []SurveyResultDay{}}
	definitions := map[string]string{survey.Version: survey.Definition}
	versionOrder := []string{survey.Version}
	versions := map[string]*SurveyResultVersion{survey.Version: {Version: survey.Version, Current: true}}
	for _, p := range participants {
		if _, exists := versions[p.Version]; !exists {
			versions[p.Version] = &SurveyResultVersion{Version: p.Version}
			definitions[p.Version] = p.Definition
			versionOrder = append(versionOrder, p.Version)
		}
		versions[p.Version].Participants++
		if p.SubmittedAt != nil {
			versions[p.Version].Submitted++
		}
	}
	if _, exists := definitions[version]; !exists {
		return result, errors.New("unknown version")
	}
	for _, v := range versionOrder {
		var d SurveyDefinition
		if err := json.Unmarshal([]byte(definitions[v]), &d); err != nil {
			return result, err
		}
		versions[v].Title = d.Title
		result.Versions = append(result.Versions, *versions[v])
	}
	var definition SurveyDefinition
	if err := json.Unmarshal([]byte(definitions[version]), &definition); err != nil {
		return result, err
	}
	result.Title = definition.Title
	for _, q := range definition.Questions {
		item := SurveyResultQuestion{ID: q.ID, Label: q.Label, Type: q.Type, Options: []SurveyResultOption{}}
		if q.Type == "choice" {
			for _, option := range q.Options {
				item.Options = append(item.Options, SurveyResultOption{Label: option})
			}
		}
		result.Questions = append(result.Questions, item)
	}
	zone, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return result, err
	}
	durations := []float64{}
	days := map[string]int{}
	for _, p := range participants {
		if p.Version != version {
			continue
		}
		result.Participants++
		if p.ConsentedAt != nil {
			result.Consented++
		}
		if p.SubmittedAt == nil {
			continue
		}
		result.Submitted++
		days[p.SubmittedAt.In(zone).Format("2006-01-02")]++
		if p.ConsentedAt != nil && !p.SubmittedAt.Before(*p.ConsentedAt) {
			durations = append(durations, p.SubmittedAt.Sub(*p.ConsentedAt).Seconds())
		}
		var answers map[string]string
		if err := json.Unmarshal([]byte(p.Answers), &answers); err != nil {
			return result, err
		}
		for i := range result.Questions {
			q := &result.Questions[i]
			answer := answers[q.ID]
			if strings.TrimSpace(answer) == "" {
				q.Missing++
				continue
			}
			if q.Type == "text" {
				q.Answered++
				continue
			}
			found := false
			for j := range q.Options {
				if q.Options[j].Label == answer {
					q.Options[j].Count++
					q.Answered++
					found = true
					break
				}
			}
			if !found {
				q.Invalid++
			}
		}
	}
	for i := range result.Questions {
		q := &result.Questions[i]
		for j := range q.Options {
			if q.Answered > 0 {
				q.Options[j].Percent = 100 * float64(q.Options[j].Count) / float64(q.Answered)
			}
		}
	}
	if result.Consented > 0 {
		result.CompletionPercent = 100 * float64(result.Submitted) / float64(result.Consented)
	}
	sort.Float64s(durations)
	result.DurationSample = len(durations)
	if len(durations) > 0 {
		for _, d := range durations {
			result.MeanSeconds += d
		}
		result.MeanSeconds /= float64(len(durations))
		middle := len(durations) / 2
		result.MedianSeconds = durations[middle]
		if len(durations)%2 == 0 {
			result.MedianSeconds = (durations[middle-1] + durations[middle]) / 2
		}
	}
	dates := []string{}
	for date := range days {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	for _, date := range dates {
		result.Daily = append(result.Daily, SurveyResultDay{Date: date, Count: days[date]})
	}
	return result, nil
}
