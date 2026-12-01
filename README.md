# Atelier 3 - Numeration

Module Go qui ecrit les nombres de 0 a 999 en lettres.
Il utilise `septante`, `huitante` et `nonante`.
Les autres nombres ne sont pas pris en charge.

Consignes : `atelier3.pdf`.

## Exemples

```go
numeration.EnLettres(31) // "trente-et-un"
numeration.EnLettres(70) // "septante"
numeration.EnLettres(99) // "nonante-neuf"
numeration.EnLettres(100) // "cent"
numeration.EnLettres(300) // "trois cents"
numeration.EnLettres(321) // "trois cent vingt-et-un"
```

`cent` prend un `s` pour 200, 300, ..., 900, mais pas si un nombre suit.

## Tests Sur NixOS

```sh
nix develop
go test ./...
```

Dans ce shell, `watch` relance les tests quand un fichier Go change.

Les tests couvrent les 100 nombres de 0 a 99, les centaines et leur pluriel.
Tous passent.

## TDD

8 cycles : 5 pour les dizaines, 3 pour les centaines.
Un commit pour chaque phase :

- Red : ajouter un test qui echoue.
- Green : ajouter le code qui le fait passer.
- Refactor : simplifier le code en gardant les tests au vert.

Les commits Red echouent volontairement aux tests.
Pour voir les cycles : `git log --oneline --reverse`.
