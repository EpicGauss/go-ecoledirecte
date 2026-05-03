package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var elevesCmd = &cobra.Command{
	Use:   "eleves",
	Short: "Lister les élèves du compte",
	RunE: func(cmd *cobra.Command, args []string) error {
		students := client.Students()
		if len(students) == 0 {
			fmt.Println("Aucun élève trouvé.")
			return nil
		}
		for _, s := range students {
			fmt.Printf("%s  %s %s  %s  %s\n", s.ID, s.Prenom, s.Nom, s.Classe, s.AnneeScolaire)
		}
		return nil
	},
}
