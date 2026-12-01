package numeration

// Options selects regional forms when true, or French forms when false.
type Options struct {
	Septante bool
	Huitante bool
	Nonante  bool
}

// EnLettres converts a number from 0 to 999999 to French using septante, huitante and nonante.
// Values outside this range are not supported.
func EnLettres(n int) string {
	return EnLettresAvecOptions(n, Options{Septante: true, Huitante: true, Nonante: true})
}

// EnLettresAvecOptions converts a number from 0 to 999999 with independent regional choices.
// Values outside this range are not supported.
func EnLettresAvecOptions(n int, options Options) string {
	if n < 0 || n > 999999 {
		return ""
	}
	return enLettres(n, options, false)
}

func enLettres(n int, options Options, avantMille bool) string {
	simples := [...]string{
		"z\u00e9ro", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit",
		"neuf", "dix", "onze", "douze", "treize", "quatorze", "quinze", "seize",
	}
	if n < len(simples) {
		return simples[n]
	}
	if n < 20 {
		return simples[10] + "-" + simples[n-10]
	}
	dizaines := [...]string{
		"", "", "vingt", "trente", "quarante", "cinquante", "soixante", "septante", "huitante", "nonante",
	}
	if n < 100 {
		if n >= 70 && n < 80 && !options.Septante {
			separateur := "-"
			if n == 71 {
				separateur = "-et-"
			}
			return dizaines[6] + separateur + enLettres(n-60, options, false)
		}
		if n >= 80 && n < 90 && !options.Huitante {
			resultat := "quatre-vingt"
			unite := n - 80
			if unite == 0 {
				if !avantMille {
					resultat += "s"
				}
			} else {
				resultat += "-" + simples[unite]
			}
			return resultat
		}
		if n >= 90 && !options.Nonante {
			return "quatre-vingt-" + enLettres(n-80, options, false)
		}
		unite := n % 10
		if unite == 0 {
			return dizaines[n/10]
		}
		separateur := "-"
		if unite == 1 {
			separateur = "-et-"
		}
		return dizaines[n/10] + separateur + simples[unite]
	}
	if n < 1000 {
		centaines := n / 100
		reste := n % 100
		resultat := "cent"
		if centaines > 1 {
			resultat = enLettres(centaines, options, false) + " " + resultat
		}
		if centaines > 1 && reste == 0 && !avantMille {
			resultat += "s"
		}
		if reste > 0 {
			resultat += " " + enLettres(reste, options, avantMille)
		}
		return resultat
	}
	milliers := n / 1000
	reste := n % 1000
	resultat := "mille"
	if milliers > 1 {
		resultat = enLettres(milliers, options, true) + " " + resultat
	}
	if reste > 0 {
		resultat += " " + enLettres(reste, options, false)
	}
	return resultat
}
