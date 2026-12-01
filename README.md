# Atelier 3 - Numeration

Module Go qui ecrit les nombres de 0 a 99 en lettres.
Il utilise `septante`, `huitante` et `nonante`.
Les autres nombres ne sont pas pris en charge.

Consignes : `atelier3.pdf`.

## Exemples

```go
numeration.EnLettres(31) // "trente-et-un"
numeration.EnLettres(70) // "septante"
numeration.EnLettres(99) // "nonante-neuf"
```

## Tests Sur NixOS

```sh
nix develop
go test ./...
```

Dans ce shell, `watch` relance les tests quand un fichier Go change.

Les 100 nombres ont chacun un test. Tous passent.

## TDD

5 cycles, avec un commit pour chaque phase :

- Red : ajouter un test qui echoue.
- Green : ajouter le code qui le fait passer.
- Refactor : simplifier le code en gardant les tests au vert.

Les commits Red echouent volontairement aux tests.
Pour voir les cycles : `git log --oneline --reverse`.
