# go-ecoledirecte

Bibliothèque cliente Go et CLI pour l'API [EcoleDirecte](https://www.ecoledirecte.com).

Portage de [hacf-fr/ecoledirecte_api](https://github.com/hacf-fr/ecoledirecte_api).

## Installation

```bash
go install github.com/EpicGauss/go-ecoledirecte/cmd/ed@latest
```

Ou compilation depuis les sources :

```bash
git clone https://github.com/EpicGauss/go-ecoledirecte
cd go-ecoledirecte
go build -o ed ./cmd/ed
```

## Démarrage rapide

Avant toute chose, suivez ces deux étapes dans l'ordre :

### 1. Créer le fichier `.env` avec vos identifiants

Dans le répertoire courant ou dans `~/.ecoledirecte/` :

```env
ED_USERNAME=votre_identifiant
ED_PASSWORD=votre_mot_de_passe
```

### 2. Construire le fichier `qcm.json` avec la commande `auth`

Si votre compte utilise des questions de sécurité (MFA), exécutez :

```bash
ed auth
```

La commande tente l'authentification jusqu'à 5 fois et, à chaque question MFA inconnue, affiche les choix possibles et vous demande de saisir le numéro de la bonne réponse. Le fichier `qcm.json` (dans `./` ou `~/.ecoledirecte/`) est construit progressivement jusqu'à ce que toutes les questions soient résolues.

Une fois ces deux étapes faites, vous pouvez utiliser n'importe quelle autre commande.

## Utilisation

```
ed [commande] [flags]

Commandes :
  auth            Construit qcm.json en répondant interactivement aux questions MFA
  eleves          Lister les élèves du compte
  devoirs         Afficher les devoirs à faire
  emploidutemps   Afficher l'emploi du temps
  notes           Afficher les dernières notes
  messages        Afficher les messages reçus
```

Toutes les commandes acceptent `--eleve <ID>` pour cibler un élève précis. Si l'option est omise, le premier élève du compte est utilisé automatiquement.

```bash
ed eleves
ed devoirs
ed emploidutemps
ed emploidutemps --jours 14   # ou -j 14
ed notes
ed messages
ed messages --famille <ID>    # utilise le compte famille au lieu de l'élève
```

## Bibliothèque

```go
import ecoledirecte "github.com/EpicGauss/go-ecoledirecte"

c, err := ecoledirecte.New(username, password)

students := c.Students()
homeworks, err := c.GetHomeworks(eleveID)
lessons,   err := c.GetLessons(eleveID, "2025-01-01", "2025-01-07")
grades,    err := c.GetGrades(eleveID, "2024-2025")
messages,  err := c.GetMessages("", eleveID, "2024-2025")
```
