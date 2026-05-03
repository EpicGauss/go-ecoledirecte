package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	ecoledirecte "github.com/EpicGauss/go-ecoledirecte"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Construit qcm.json en répondant interactivement aux questions MFA",
	// Override le PersistentPreRunE parent qui ferait une auth automatique.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		ecoledirecte.LoadEnv(ecoledirecte.ConfigFile(".env"))
		username := os.Getenv("ED_USERNAME")
		password := os.Getenv("ED_PASSWORD")
		if username == "" || password == "" {
			return fmt.Errorf("ED_USERNAME et ED_PASSWORD doivent être définis dans .env")
		}

		qcmFile := ecoledirecte.ConfigFile("qcm.json")
		scanner := bufio.NewScanner(os.Stdin)

		for attempt := 1; attempt <= 5; attempt++ {
			fmt.Printf("Tentative %d/5…\n", attempt)
			_, err := ecoledirecte.New(username, password)
			if err == nil {
				fmt.Println("Authentification réussie. Le fichier qcm.json est complet.")
				return nil
			}

			var mfaErr *ecoledirecte.MFAError
			if !errors.As(err, &mfaErr) {
				return err
			}

			fmt.Printf("\nQuestion MFA : %s\n", mfaErr.Question)
			for i, c := range mfaErr.Choices {
				fmt.Printf("  %d) %s\n", i+1, c)
			}

			var chosen int
			for {
				fmt.Print("Votre réponse (numéro) : ")
				if !scanner.Scan() {
					return fmt.Errorf("lecture interrompue")
				}
				n, err2 := strconv.Atoi(strings.TrimSpace(scanner.Text()))
				if err2 == nil && n >= 1 && n <= len(mfaErr.Choices) {
					chosen = n
					break
				}
				fmt.Printf("Entrez un nombre entre 1 et %d.\n", len(mfaErr.Choices))
			}

			// Mettre à jour qcm.json : garder uniquement la réponse choisie pour cette question.
			qcm := loadQCMFile(qcmFile)
			qcm[mfaErr.Question] = []string{mfaErr.Choices[chosen-1]}
			saveQCMFile(qcmFile, qcm)
			fmt.Printf("Réponse « %s » enregistrée dans %s\n\n", mfaErr.Choices[chosen-1], qcmFile)
		}

		return fmt.Errorf("authentification échouée après 5 tentatives")
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
}

func loadQCMFile(filename string) map[string][]string {
	qcm := map[string][]string{}
	data, err := os.ReadFile(filename)
	if err != nil {
		return qcm
	}
	json.Unmarshal(data, &qcm)
	return qcm
}

func saveQCMFile(filename string, qcm map[string][]string) {
	data, _ := json.MarshalIndent(qcm, "", "    ")
	os.WriteFile(filename, data, 0644)
}
