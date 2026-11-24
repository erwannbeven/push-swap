# push-swap

Projet de tri avec deux piles (`a` et `b`) et un jeu de 11 instructions, écrit en **Go** (bibliothèque standard uniquement).

Le projet fournit deux programmes :

- **push-swap** : calcule et affiche la liste d'instructions qui trie les entiers reçus en argument.
- **checker** : lit des instructions sur l'entrée standard, les exécute sur la pile `a` et affiche `OK` (pile `a` triée et `b` vide) ou `KO`.

## Prérequis

- Go 1.21 ou plus récent (vérifier avec `go version`)

## Compilation

À la racine du projet :

```bash
go build -o checker ./cmd/checker
go build -o push-swap ./cmd/push-swap
```

Sous Windows (PowerShell), ajouter l'extension `.exe` :

```powershell
go build -o checker.exe ./cmd/checker
go build -o push-swap.exe ./cmd/push-swap
```

## Utilisation

### push-swap

Les entiers sont passés dans un seul argument. Le premier est le sommet de la pile.

```bash
$ ./push-swap "2 1 3 6 5 8"
pb
pb
ra
sa
...
```

### checker

Le checker prend la même pile en argument et lit les instructions sur l'entrée standard.

```bash
$ echo -e "rra\npb\nsa\nrra\npa" | ./checker "3 2 1 0"
OK
```

### Les deux ensemble

```bash
ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"    # OK
ARG="4 67 3 87 23"; ./push-swap "$ARG" | wc -l               # nombre d'instructions
```

Équivalent PowerShell :

```powershell
$ARG = "4 67 3 87 23"; & .\push-swap.exe $ARG | & .\checker.exe $ARG
$ARG = "4 67 3 87 23"; & .\push-swap.exe $ARG | Measure-Object -Line
```

## Gestion des erreurs

En cas d'erreur, `Error` est écrit sur la **sortie d'erreur** et le programme se termine avec le code 1.

| Cas | Programme |
|---|---|
| argument qui n'est pas un entier | push-swap, checker |
| doublon | push-swap, checker |
| instruction inconnue ou mal formatée | checker |

Sans argument, les deux programmes n'affichent rien.

```bash
$ ./push-swap "0 one 2 3"
Error
$ ./push-swap "1 2 1"
Error
$ ./push-swap
$
```

## Instructions disponibles

| Instruction | Effet |
|---|---|
| `pa` / `pb` | pousse le sommet de `b` vers `a` / de `a` vers `b` |
| `sa` / `sb` / `ss` | échange les 2 premiers éléments de `a` / `b` / des deux |
| `ra` / `rb` / `rr` | rotation vers le haut de `a` / `b` / des deux |
| `rra` / `rrb` / `rrr` | rotation vers le bas de `a` / `b` / des deux |

## Algorithme

Les nombres sont d'abord remplacés par leur rang (0 à n-1), ce qui permet de traiter de la même façon négatifs, grands entiers, etc. La stratégie dépend ensuite de la taille :

| Taille | Stratégie |
|---|---|
| déjà triée | aucune instruction |
| 2 | `sa` si besoin |
| 3 | cas par cas (2 instructions maximum) |
| 4 à 5 | les plus petits sont envoyés dans `b`, les 3 restants sont triés, puis `pa` |
| plus de 5 | tri radix (par bits sur les rangs) |

Résultats mesurés : 
n=100 : min=1084 moyenne=1084 max=1084
n=500 : min=6784 moyenne=6784 max=6784

## Architecture

```
push-swap/
├── cmd/
│   ├── checker/main.go       # programme checker
│   └── push-swap/main.go     # programme push-swap
└── pushswap/                 # package partagé
    ├── parse.go              # conversion des arguments en entiers
    ├── validate.go           # détection des doublons
    ├── operations.go         # les 11 instructions sur les piles
    ├── checker.go            # lecture et exécution des instructions
    ├── sort.go               # point d'entrée du tri, calcul des rangs
    ├── sort_small.go         # tri de 3 à 5 éléments
    └── radix.go              # tri radix
```

## Tests

```bash
go test ./...                 # lance tous les tests
go test -cover ./pushswap     # avec la couverture (99,2 % actuellement)
go vet ./...                  # analyse statique
gofmt -l .                    # liste les fichiers mal formatés (aucun attendu)
```

Les tests couvrent les cas limites : liste vide, une seule valeur, liste déjà triée, négatifs, bornes des entiers, doublons, entrées invalides, instructions inconnues et opérations sur piles vides.

## Auteurs

Erwann BEVEN