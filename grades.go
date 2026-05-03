package ecoledirecte

// Grade represents a single graded assignment.
type Grade struct {
	ID      int
	Date    string
	Matiere string
	Devoir  string // assignment description
	Valeur  string // e.g. "15,5"
	NoteSur string // e.g. "20"
	Coef    string
	Periode string // codePeriode
}

// GetGrades returns all grades for the given student and school year.
// anneeScolaire is formatted as "2024-2025".
func (c *Client) GetGrades(eleveID, anneeScolaire string) ([]Grade, error) {
	payload := "data={'anneeScolaire': '" + anneeScolaire + "'}"
	result, err := c.request("POST", "/eleves/"+eleveID+"/notes.awp",
		map[string]string{"verbe": "get", "v": apiVersion}, payload)
	if err != nil {
		return nil, err
	}
	data, ok := result["data"].(map[string]any)
	if !ok {
		return nil, nil
	}
	notes, ok := data["notes"].([]any)
	if !ok {
		return nil, nil
	}
	grades := make([]Grade, 0, len(notes))
	for _, item := range notes {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		g := Grade{
			Date:    strField(m, "date"),
			Matiere: strField(m, "libelleMatiere"),
			Devoir:  strField(m, "devoir"),
			Valeur:  strField(m, "valeur"),
			NoteSur: strField(m, "noteSur"),
			Coef:    strField(m, "coef"),
			Periode: strField(m, "codePeriode"),
		}
		if id, ok := m["id"].(float64); ok {
			g.ID = int(id)
		}
		grades = append(grades, g)
	}
	return grades, nil
}
