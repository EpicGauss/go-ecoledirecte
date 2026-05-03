package ecoledirecte

import (
	"fmt"
	"sort"
)

// Lesson represents a scheduled class.
type Lesson struct {
	Date    string // YYYY-MM-DD
	Start   string // HH:MM
	End     string // HH:MM
	Matiere string
	Prof    string
	Salle   string
	Annule  bool
}

// GetLessons returns lessons between dateDebut and dateFin (YYYY-MM-DD),
// sorted by date and start time. Phantom entries with no subject are excluded.
func (c *Client) GetLessons(eleveID, dateDebut, dateFin string) ([]Lesson, error) {
	raw, err := c.fetchLessons(eleveID, dateDebut, dateFin)
	if err != nil {
		return nil, err
	}

	var lessons []Lesson
	for _, l := range raw {
		start := strField(l, "start_date")
		if len(start) < 16 || start[11:16] == "00:00" || strField(l, "matiere") == "" {
			continue
		}
		end := strField(l, "end_date")
		fin := ""
		if len(end) >= 16 {
			fin = end[11:16]
		}
		lesson := Lesson{
			Date:    start[:10],
			Start:   start[11:16],
			End:     fin,
			Matiere: strField(l, "matiere"),
			Prof:    strField(l, "prof"),
			Salle:   strField(l, "salle"),
		}
		if v, ok := l["isAnnule"].(bool); ok {
			lesson.Annule = v
		}
		lessons = append(lessons, lesson)
	}

	sort.Slice(lessons, func(i, j int) bool {
		if lessons[i].Date != lessons[j].Date {
			return lessons[i].Date < lessons[j].Date
		}
		return lessons[i].Start < lessons[j].Start
	})
	return lessons, nil
}

func (c *Client) fetchLessons(eleveID, dateDebut, dateFin string) ([]map[string]any, error) {
	payload := fmt.Sprintf("data={'dateDebut': '%s','dateFin': '%s','avecTrous': false}", dateDebut, dateFin)
	result, err := c.request("POST", "/E/"+eleveID+"/emploidutemps.awp",
		map[string]string{"verbe": "get", "v": apiVersion}, payload)
	if err != nil {
		return nil, err
	}
	raw, ok := result["data"].([]any)
	if !ok {
		return nil, nil
	}
	var lessons []map[string]any
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok {
			lessons = append(lessons, m)
		}
	}
	return lessons, nil
}
