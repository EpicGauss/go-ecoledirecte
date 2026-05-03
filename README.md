# go-ecoledirecte

Go client library and CLI for the [EcoleDirecte](https://www.ecoledirecte.com) API.

Port of [hacf-fr/ecoledirecte_api](https://github.com/hacf-fr/ecoledirecte_api).

## Install

```bash
go install github.com/EpicGauss/go-ecoledirecte/cmd/ed@latest
```

Or build from source:

```bash
git clone https://github.com/EpicGauss/go-ecoledirecte
cd go-ecoledirecte
go build -o ed ./cmd/ed
```

## Configuration

Create a `.env` file in the current directory or in `~/.ecoledirecte/`:

```env
ED_USERNAME=votre_identifiant
ED_PASSWORD=votre_mot_de_passe
```

### MFA

If your account uses security questions, the first login will save all possible answers to `qcm.json` (in `./` or `~/.ecoledirecte/`). Edit the file to keep only the correct answer for each question, then re-run.

## Usage

```
ed [command] [flags]

Commands:
  eleves          Lister les élèves du compte
  devoirs         Afficher les devoirs à faire
  emploidutemps   Afficher l'emploi du temps
  notes           Afficher les dernières notes
  messages        Afficher les messages reçus
```

All commands accept `--eleve <ID>` to target a specific student. If omitted, the first student on the account is used automatically.

```bash
ed eleves
ed devoirs
ed emploidutemps
ed emploidutemps --jours 14   # or -j 14
ed notes
ed messages
ed messages --famille <ID>    # use family account instead of student
```

## Library

```go
import ecoledirecte "github.com/EpicGauss/go-ecoledirecte"

c, err := ecoledirecte.New(username, password)

students := c.Students()
homeworks, err := c.GetHomeworks(eleveID)
lessons,   err := c.GetLessons(eleveID, "2025-01-01", "2025-01-07")
grades,    err := c.GetGrades(eleveID, "2024-2025")
messages,  err := c.GetMessages("", eleveID, "2024-2025")
```
