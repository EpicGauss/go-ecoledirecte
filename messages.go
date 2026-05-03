package ecoledirecte

import "strings"

// Message represents a received message.
type Message struct {
	ID    int
	Date  string
	Objet string
	De    string // "Prénom NOM (fonction)"
	Lu    bool
}

// GetMessages returns received messages for a student (eleveID) or a family
// account (familyID). Pass the other as an empty string.
// anneeScolaire is formatted as "2024-2025".
func (c *Client) GetMessages(familyID, eleveID, anneeScolaire string) ([]Message, error) {
	var path string
	if eleveID != "" {
		path = "/eleves/" + eleveID + "/messages.awp"
	} else {
		path = "/familles/" + familyID + "/messages.awp"
	}
	payload := `data={"anneeMessages":"` + anneeScolaire + `"}`
	result, err := c.request("POST", path, map[string]string{
		"force":           "false",
		"typeRecuperation": "received",
		"idClasseur":      "0",
		"orderBy":         "date",
		"order":           "desc",
		"query":           "",
		"onlyRead":        "",
		"page":            "0",
		"itemsPerPage":    "100",
		"getAll":          "0",
		"verbe":           "get",
		"v":               apiVersion,
	}, payload)
	if err != nil {
		return nil, err
	}
	data, ok := result["data"].(map[string]any)
	if !ok {
		return nil, nil
	}
	messages, ok := data["messages"].(map[string]any)
	if !ok {
		return nil, nil
	}
	received, ok := messages["received"].([]any)
	if !ok {
		return nil, nil
	}
	msgs := make([]Message, 0, len(received))
	for _, item := range received {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		msg := Message{
			Date:  strField(m, "date"),
			Objet: strField(m, "objet"),
		}
		if id, ok := m["id"].(float64); ok {
			msg.ID = int(id)
		}
		if lu, ok := m["read"].(bool); ok {
			msg.Lu = lu
		}
		if from, ok := m["from"].(map[string]any); ok {
			parts := strings.TrimSpace(strField(from, "prenom") + " " + strField(from, "nom"))
			if fn := strField(from, "fonction"); fn != "" {
				parts += " (" + fn + ")"
			}
			msg.De = strings.TrimSpace(parts)
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}
