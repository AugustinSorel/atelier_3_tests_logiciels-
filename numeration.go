package numeration

// EnLettres converts a number from 0 to 99 to French using septante, huitante and nonante.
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
		if unite == 1 {
			return dizaines[n/10] + "-et-un"
		}
		if unite >= 2 {
			return dizaines[n/10] + "-" + simples[unite]
		}
	}
	return ""
}
