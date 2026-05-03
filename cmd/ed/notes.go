package main

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

var notesCmd = &cobra.Command{
	Use:   "notes",
	Short: "Afficher les dernières notes",
	RunE: func(cmd *cobra.Command, args []string) error {
		eleveID, err := resolveEleve()
		if err != nil {
			return err
		}
		grades, err := client.GetGrades(eleveID, anneeScolaireFor(eleveID))
		if err != nil {
			return err
		}
		if len(grades) == 0 {
			fmt.Println("Aucune note.")
			return nil
		}
		sort.Slice(grades, func(i, j int) bool {
			return grades[i].Date > grades[j].Date
		})
		currentDate := ""
		for _, g := range grades {
			if g.Date != currentDate {
				currentDate = g.Date
				fmt.Printf("\n%s\n", currentDate)
			}
			note := g.Valeur
			if g.NoteSur != "" {
				note += "/" + g.NoteSur
			}
			coef := ""
			if g.Coef != "" && g.Coef != "1" {
				coef = "  coef " + g.Coef
			}
			fmt.Printf("  %-32s  %-8s  %s%s\n", g.Matiere, note, g.Devoir, coef)
		}
		return nil
	},
}
