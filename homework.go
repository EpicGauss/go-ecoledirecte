package ecoledirecte

import "sort"

// Homework represents a single homework assignment.
type Homework struct {
	Date     string
	Matiere  string
	Contenu  string
	Effectue bool
	HasDocs  bool
}

// GetHomeworks returns all upcoming homeworks for the given student, sorted by
// date. Content is fetched via a per-date detail request.
func (c *Client) GetHomeworks(eleveID string) ([]Homework, error) {
	days, err := c.fetchHomeworkDays(eleveID)
	if err != nil {
		return nil, err
	}

	dates := make([]string, 0, len(days))
	for d := range days {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	var result []Homework
	for _, date := range dates {
		detail, err := c.fetchHomeworkDetail(eleveID, date)
		if err != nil {
			return nil, err
		}
		for _, devoir := range days[date] {
			hw := Homework{
				Date:    date,
				Matiere: strField(devoir, "matiere"),
			}
			if v, ok := devoir["effectue"].(bool); ok {
				hw.Effectue = v
			}
			if v, ok := devoir["documentsAFaire"].(bool); ok {
				hw.HasDocs = v
			}
			if id, ok := devoir["idDevoir"].(float64); ok {
				if m, found := detail[int(id)]; found {
					if aFaire, ok := m["aFaire"].(map[string]any); ok {
						hw.Contenu = decodeContenu(strField(aFaire, "contenu"))
					}
				}
			}
			result = append(result, hw)
		}
	}
	return result, nil
}

func (c *Client) fetchHomeworkDays(eleveID string) (map[string][]map[string]any, error) {
	result, err := c.request("POST", "/Eleves/"+eleveID+"/cahierdetexte.awp",
		map[string]string{"verbe": "get", "v": apiVersion}, "data={}")
	if err != nil {
		return nil, err
	}
	raw, ok := result["data"].(map[string]any)
	if !ok {
		return nil, nil
	}
	days := map[string][]map[string]any{}
	for date, items := range raw {
		list, ok := items.([]any)
		if !ok {
			continue
		}
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				days[date] = append(days[date], m)
			}
		}
	}
	return days, nil
}

func (c *Client) fetchHomeworkDetail(eleveID, date string) (map[int]map[string]any, error) {
	result, err := c.request("POST", "/Eleves/"+eleveID+"/cahierdetexte/"+date+".awp",
		map[string]string{"verbe": "get", "v": apiVersion}, "data={}")
	if err != nil {
		return nil, err
	}
	data, ok := result["data"].(map[string]any)
	if !ok {
		return nil, nil
	}
	matieres, ok := data["matieres"].([]any)
	if !ok {
		return nil, nil
	}
	byID := map[int]map[string]any{}
	for _, item := range matieres {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if id, ok := m["id"].(float64); ok {
			byID[int(id)] = m
		}
	}
	return byID, nil
}
