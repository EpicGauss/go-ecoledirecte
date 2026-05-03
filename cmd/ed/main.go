package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	ecoledirecte "github.com/EpicGauss/go-ecoledirecte"
)

var client *ecoledirecte.Client
var eleveFlag string

var rootCmd = &cobra.Command{
	Use:   "ed",
	Short: "CLI pour l'API EcoleDirecte",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		ecoledirecte.LoadEnv(ecoledirecte.ConfigFile(".env"))
		username := os.Getenv("ED_USERNAME")
		password := os.Getenv("ED_PASSWORD")
		if username == "" || password == "" {
			return fmt.Errorf("ED_USERNAME et ED_PASSWORD doivent être définis dans .env")
		}
		var err error
		client, err = ecoledirecte.New(username, password)
		return err
	},
}

func resolveEleve() (string, error) {
	if eleveFlag != "" {
		return eleveFlag, nil
	}
	students := client.Students()
	if len(students) == 0 {
		return "", fmt.Errorf("aucun élève trouvé; utilisez --eleve pour spécifier l'ID")
	}
	return students[0].ID, nil
}

func anneeScolaireFor(id string) string {
	for _, s := range client.Students() {
		if s.ID == id {
			return s.AnneeScolaire
		}
	}
	return ""
}

func init() {
	rootCmd.PersistentFlags().StringVar(&eleveFlag, "eleve", "", "ID de l'élève (détecté automatiquement si absent)")
	rootCmd.AddCommand(devoirsCmd, elevesCmd, emploiCmd, messagesCmd, notesCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
