package handlers

import (
	"encoding/json"
	"math"
	"otornado-backend/internal/models"
	"testing"
	"time"
)

func TestSurveyResultsSeparateVersionsAndDrafts(t *testing.T) {
	definition := SurveyDefinition{Title: "Atual", Questions: []SurveyQuestion{{ID: "q", Label: "Avaliação", Type: "choice", Options: []string{"Sim", "Não", "Talvez"}}, {ID: "text", Label: "Comentário", Type: "text"}}}
	b, _ := json.Marshal(definition)
	old := definition
	old.Title = "Anterior"
	oldJSON, _ := json.Marshal(old)
	survey := models.SurveyAccess{ID: "survey", Version: "v2", Definition: string(b)}
	consent := time.Date(2026, 10, 18, 1, 58, 0, 0, time.UTC)
	sent1 := consent.Add(time.Minute)
	sent2 := consent.Add(3 * time.Minute)
	sent3 := consent.Add(5 * time.Minute)
	participants := []models.SurveyParticipant{
		{Version: "v2", Definition: string(b), Answers: `{"q":"Sim","text":"Comentário"}`, ConsentedAt: &consent, SubmittedAt: &sent1},
		{Version: "v2", Definition: string(b), Answers: `{"q":"Não"}`, ConsentedAt: &consent, SubmittedAt: &sent2},
		{Version: "v2", Definition: string(b), Answers: `{"q":"opção removida"}`, ConsentedAt: &consent, SubmittedAt: &sent3},
		{Version: "v2", Definition: string(b), Answers: `{"q":"Talvez"}`, ConsentedAt: &consent},
		{Version: "v2", Definition: string(b), Answers: `{}`},
		{Version: "v1", Definition: string(oldJSON), Answers: `{"q":"Talvez"}`, ConsentedAt: &consent, SubmittedAt: &sent1},
	}
	result, err := buildSurveyResults(survey, participants, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Participants != 5 || result.Consented != 4 || result.Submitted != 3 || result.CompletionPercent != 75 {
		t.Fatalf("Wrong cohort: %+v", result)
	}
	if result.DurationSample != 3 || result.MedianSeconds != 180 || result.MeanSeconds != 180 {
		t.Fatalf("Wrong duration: %+v", result)
	}
	q := result.Questions[0]
	if q.Answered != 2 || q.Invalid != 1 || q.Options[0].Count != 1 || q.Options[0].Percent != 50 || q.Options[2].Count != 0 {
		t.Fatalf("Draft or old version leaked: %+v", q)
	}
	if result.Questions[1].Answered != 1 || result.Questions[1].Missing != 2 {
		t.Fatal("Open question missingness is incorrect")
	}
	if len(result.Daily) != 1 || result.Daily[0].Date != "2026-10-17" || result.Daily[0].Count != 3 {
		t.Fatalf("Wrong local date: %+v", result.Daily)
	}
	older, err := buildSurveyResults(survey, participants, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if older.Participants != 1 || older.Title != "Anterior" || older.Questions[0].Options[2].Count != 1 {
		t.Fatal("Version filter failed")
	}
	if _, err := buildSurveyResults(survey, participants, "missing"); err == nil {
		t.Fatal("Accepted nonexistent version")
	}
}

func TestSurveyResultsEmptyAndEvenMedian(t *testing.T) {
	survey := models.SurveyAccess{ID: "survey", Version: "v", Definition: `{"title":"Empty","questions":[{"id":"q","label":"Question","type":"choice","options":["A","B"]}]}`}
	empty, err := buildSurveyResults(survey, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if empty.Participants != 0 || empty.DurationSample != 0 || math.IsNaN(empty.CompletionPercent) || len(empty.Versions) != 1 || len(empty.Questions[0].Options) != 2 {
		t.Fatal("Invalid empty results")
	}
	start := time.Now()
	end1 := start.Add(time.Minute)
	end2 := start.Add(3 * time.Minute)
	p := []models.SurveyParticipant{{Version: "v", Definition: survey.Definition, Answers: `{}`, ConsentedAt: &start, SubmittedAt: &end1}, {Version: "v", Definition: survey.Definition, Answers: `{}`, ConsentedAt: &start, SubmittedAt: &end2}}
	result, err := buildSurveyResults(survey, p, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.MedianSeconds != 120 || result.Questions[0].Missing != 2 || result.Questions[0].Answered != 0 {
		t.Fatal("Wrong even median or missing denominator")
	}
}
