package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var familleFlag string

var messagesCmd = &cobra.Command{
	Use:   "messages",
	Short: "Afficher les messages reçus",
	RunE: func(cmd *cobra.Command, args []string) error {
		var familyID, eleveID, anneeScolaire string

		if familleFlag != "" {
			familyID = familleFlag
		} else {
			var err error
			eleveID, err = resolveEleve()
			if err != nil {
				return err
			}
			anneeScolaire = anneeScolaireFor(eleveID)
		}

		msgs, err := client.GetMessages(familyID, eleveID, anneeScolaire)
		if err != nil {
			return err
		}
		if len(msgs) == 0 {
			fmt.Println("Aucun message.")
			return nil
		}
		for _, m := range msgs {
			lu := "●"
			if m.Lu {
				lu = "○"
			}
			fmt.Printf("%s  %s  %s  %s\n", m.Date, lu, m.De, m.Objet)
		}
		return nil
	},
}

func init() {
	messagesCmd.Flags().StringVar(&familleFlag, "famille", "", "ID du compte famille (utilise l'élève par défaut)")
}
