package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var joursFlag int

var emploiCmd = &cobra.Command{
	Use:   "emploidutemps",
	Short: "Afficher l'emploi du temps",
	RunE: func(cmd *cobra.Command, args []string) error {
		eleveID, err := resolveEleve()
		if err != nil {
			return err
		}
		today := time.Now()
		dateDebut := today.Format("2006-01-02")
		dateFin := today.AddDate(0, 0, joursFlag).Format("2006-01-02")

		lessons, err := client.GetLessons(eleveID, dateDebut, dateFin)
		if err != nil {
			return err
		}
		if len(lessons) == 0 {
			fmt.Println("Aucun cours.")
			return nil
		}
		currentDate := ""
		for _, l := range lessons {
			if l.Date != currentDate {
				currentDate = l.Date
				fmt.Printf("\n%s\n", currentDate)
			}
			annule := ""
			if l.Annule {
				annule = " [ANNULÉ]"
			}
			fmt.Printf("  %s-%s  %s%s  %s  %s\n", l.Start, l.End, l.Matiere, annule, l.Prof, l.Salle)
		}
		return nil
	},
}

func init() {
	emploiCmd.Flags().IntVarP(&joursFlag, "jours", "j", 7, "nombre de jours à afficher")
}
