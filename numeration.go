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
	switch n {
	case 20:
		return "vingt"
	case 30:
		return "trente"
	case 40:
		return "quarante"
	case 50:
		return "cinquante"
	case 60:
		return "soixante"
	case 70:
		return "septante"
	case 80:
		return "huitante"
	case 90:
		return "nonante"
	}
	return ""
}
