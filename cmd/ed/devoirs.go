package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var devoirsCmd = &cobra.Command{
	Use:   "devoirs",
	Short: "Afficher les devoirs à faire",
	RunE: func(cmd *cobra.Command, args []string) error {
		eleveID, err := resolveEleve()
		if err != nil {
			return err
		}
		homeworks, err := client.GetHomeworks(eleveID)
		if err != nil {
			return err
		}
		if len(homeworks) == 0 {
			fmt.Println("Aucun devoir.")
			return nil
		}
		currentDate := ""
		for _, hw := range homeworks {
			if hw.Date != currentDate {
				currentDate = hw.Date
				fmt.Printf("\n%s\n", currentDate)
			}
			matiere := hw.Matiere
			if matiere == "" {
				matiere = "?"
			}
			effectue := "○"
			if hw.Effectue {
				effectue = "✓"
			}
			docs := ""
			if hw.HasDocs {
				docs = " 📎"
			}
			fmt.Printf("  [%s] %s%s: %s\n", effectue, matiere, docs, hw.Contenu)
		}
		return nil
	},
}
