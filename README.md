# Atelier 3 - Numeration par TDD

Etape 1 : convertir les entiers de 0 a 99 en lettres, en Go.
Les consignes originales sont dans `atelier3.pdf`.

## Utilisation

Le package `numeration` du module `atelier3` expose une seule fonction :

```go
numeration.EnLettres(0)  // "z\u00e9ro"
numeration.EnLettres(31) // "trente-et-un"
numeration.EnLettres(70) // "septante"
numeration.EnLettres(81) // "huitante-et-un"
numeration.EnLettres(99) // "nonante-neuf"
```

La conversion utilise `septante`, `huitante` et `nonante`, comme demande
pour cette etape. Les mots sont relies par des traits d'union, avec `-et-un`
pour 21, 31, 41, 51, 61, 71, 81 et 91.

Les valeurs hors de `0..99` ne font pas partie du contrat de cette etape.
Les centaines, les milliers et les options regionales ne sont pas implementes.

## Developpement Sur NixOS

```sh
nix develop
go test ./...
go vet ./...
gofmt -w numeration.go numeration_test.go
```

Pour relancer les tests automatiquement lors des modifications des fichiers Go :

```sh
watch
```

Sans entrer dans le shell de developpement :

```sh
nix develop --command go test -count=1 -v -cover ./...
```

## Historique TDD

Chaque cycle a suivi : ajout de tests et verification de leur echec (Red),
implementation et verification de tous les tests (Green), puis suppression
des redondances sans changer le comportement (Refactor).

| Comportement | Red | Green | Refactor |
| --- | --- | --- | --- |
| 0 a 16 | `29bce9f` | `f343ecc` | `3645506` : table des libelles simples |
| 17 a 19 | `c17fec3` | `335a4b9` | `f82530c` : reutilisation de dix et des unites |
| Dizaines exactes | `6a723ab` | `20c545e` | `5cb8256` : table des dizaines |
| Dizaines et unites | `293a8fd` | `13a23ed` | `7a51ecd` : decomposition commune, sans recursion inutile |
| Cas et un | `fc86ea5` | `f75cb46` | `89c5ab6` : composition commune et choix du separateur |

Les commits Red echouent volontairement aux tests. Les commits Green et
Refactor passent tous les tests disponibles a ce stade.

Apres ces cinq cycles, le test tabulaire a ete complete avec les resultats
attendus explicites des 100 valeurs. Ce complement verifie une implementation
deja verte : ce n'est pas un nouveau cycle Red. Les tests n'utilisent pas
l'algorithme de conversion pour produire les resultats attendus et exercent
uniquement la fonction publique depuis un package de test externe.

Verification finale : les 100 cas passent, `go vet ./...` ne signale aucun
probleme et la couverture des instructions est de 93,3 %. La seule instruction
non couverte est le retour hors de la plage prise en charge, volontairement
hors du contrat de l'etape 1.
