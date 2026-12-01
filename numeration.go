package numeration

// EnLettres converts a number from 0 to 9999 to French using septante, huitante and nonante.
// Values outside this range are not supported.
func EnLettres(n int) string {
	simples := [...]string{
		"z\u00e9ro", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit",
		"neuf", "dix", "onze", "douze", "treize", "quatorze", "quinze", "seize",
	}
	if n >= 0 && n < len(simples) {
		return simples[n]
	}
	if n >= 17 && n <= 19 {
		return simples[10] + "-" + simples[n-10]
	}
	dizaines := [...]string{
		"", "", "vingt", "trente", "quarante", "cinquante", "soixante", "septante", "huitante", "nonante",
	}
	if n >= 20 && n <= 99 {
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
	if n >= 100 && n <= 999 {
		centaines := n / 100
		reste := n % 100
		resultat := "cent"
		if centaines > 1 {
			resultat = EnLettres(centaines) + " " + resultat
		}
		if centaines > 1 && reste == 0 {
			resultat += "s"
		}
		if reste > 0 {
			resultat += " " + EnLettres(reste)
		}
		return resultat
	}
	if n == 1000 {
		return "mille"
	}
	if n > 1000 && n <= 1999 {
		return "mille " + EnLettres(n-1000)
	}
	if n >= 2000 && n <= 9999 {
		resultat := EnLettres(n/1000) + " mille"
		if reste := n % 1000; reste > 0 {
			resultat += " " + EnLettres(reste)
		}
		return resultat
	}
	return ""
}
