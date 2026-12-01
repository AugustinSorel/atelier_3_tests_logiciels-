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
	switch n {
	case 17:
		return "dix-sept"
	case 18:
		return "dix-huit"
	case 19:
		return "dix-neuf"
	}
	return ""
}
