# Atelier 3 - Numeration

Module Go qui ecrit les nombres de 0 a 999999 en lettres.
Par defaut, il utilise `septante`, `huitante` et `nonante`.
Les autres nombres ne sont pas pris en charge.

Consignes : `atelier3.pdf`.

## Exemples

```go
numeration.EnLettres(31)     // "trente-et-un"
numeration.EnLettres(300)    // "trois cents"
numeration.EnLettres(200200) // "deux cent mille deux cents"
```

`cent` prend un `s` pour 200, 300, ..., 900, mais pas si un nombre suit.
Devant `mille`, `cent` reste au singulier. `mille` ne prend jamais de `s`.

## Options

`EnLettresAvecOptions` permet de choisir chaque forme :

- `Septante` : `true` pour septante, `false` pour soixante-dix.
- `Huitante` : `true` pour huitante, `false` pour quatre-vingts.
- `Nonante` : `true` pour nonante, `false` pour quatre-vingt-dix.

```go
numeration.EnLettresAvecOptions(80, numeration.Options{}) // "quatre-vingts"

options := numeration.Options{Septante: true, Nonante: true}
numeration.EnLettresAvecOptions(71, options) // "septante-et-un"
numeration.EnLettresAvecOptions(81, options) // "quatre-vingt-un"
```

`Options{}` donne les formes francaises. Les options s'appliquent aussi aux centaines et milliers.
`quatre-vingts` perd son `s` devant un nombre ou `mille`.

## Tests Sur NixOS

```sh
nix develop
go test ./...
```

Dans ce shell, `watch` relance les tests quand un fichier Go change.

Les tests couvrent les nombres, leurs accords et les 8 combinaisons d'options.
Tous passent.

## TDD

14 cycles TDD, dont 3 pour les options.
Un commit pour chaque phase :

- Red : ajouter un test qui echoue.
- Green : ajouter le code qui le fait passer.
- Refactor : simplifier le code en gardant les tests au vert.

Les commits Red echouent volontairement aux tests.
Pour voir les cycles : `git log --oneline --reverse`.
