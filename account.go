package ecoledirecte

import "fmt"

// Student represents a student linked to the authenticated account.
type Student struct {
	ID            string
	Nom           string
	Prenom        string
	Classe        string
	AnneeScolaire string
}

// Students returns the students found in the login response.
// For a parent account this is the list of children; for a student
// account it contains a single entry for the account holder.
func (c *Client) Students() []Student {
	return c.students
}

func (c *Client) parseLoginResponse(result map[string]any) {
	data, ok := result["data"].(map[string]any)
	if !ok {
		return
	}
	accounts, ok := data["accounts"].([]any)
	if !ok {
		return
	}
	for _, raw := range accounts {
		account, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		profile, ok := account["profile"].(map[string]any)
		if !ok {
			continue
		}

		// Parent account: students are listed in profile.eleves.
		if eleves, ok := profile["eleves"].([]any); ok {
			for _, e := range eleves {
				eleve, ok := e.(map[string]any)
				if !ok {
					continue
				}
				s := Student{
					Nom:           strField(eleve, "nom"),
					Prenom:        strField(eleve, "prenom"),
					AnneeScolaire: strField(eleve, "anneeScolaireCourante"),
				}
				if id, ok := eleve["id"].(float64); ok {
					s.ID = fmt.Sprintf("%d", int(id))
				}
				if classe, ok := eleve["classe"].(map[string]any); ok {
					s.Classe = strField(classe, "libelle")
				}
				c.students = append(c.students, s)
			}
			continue
		}

		// Student account: the account itself is the student.
		if strField(account, "typeCompte") == "E" {
			s := Student{
				Nom:           strField(account, "nomLogin"),
				Prenom:        strField(account, "prenomLogin"),
				AnneeScolaire: strField(profile, "anneeScolaireCourante"),
			}
			if id, ok := account["id"].(float64); ok {
				s.ID = fmt.Sprintf("%d", int(id))
			}
			if classe, ok := profile["classe"].(map[string]any); ok {
				s.Classe = strField(classe, "libelle")
			}
			c.students = append(c.students, s)
		}
	}
}
