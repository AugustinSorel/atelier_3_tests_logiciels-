package numeration_test

import (
	"strconv"
	"testing"

	"atelier3"
)

func TestEnLettres(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "z\u00e9ro"},
		{1, "un"},
		{2, "deux"},
		{3, "trois"},
		{4, "quatre"},
		{5, "cinq"},
		{6, "six"},
		{7, "sept"},
		{8, "huit"},
		{9, "neuf"},
		{10, "dix"},
		{11, "onze"},
		{12, "douze"},
		{13, "treize"},
		{14, "quatorze"},
		{15, "quinze"},
		{16, "seize"},
		{17, "dix-sept"},
		{18, "dix-huit"},
		{19, "dix-neuf"},
		{20, "vingt"},
		{30, "trente"},
		{40, "quarante"},
		{50, "cinquante"},
		{60, "soixante"},
		{70, "septante"},
		{80, "huitante"},
		{90, "nonante"},
		{22, "vingt-deux"},
		{23, "vingt-trois"},
		{29, "vingt-neuf"},
		{32, "trente-deux"},
		{45, "quarante-cinq"},
		{56, "cinquante-six"},
		{67, "soixante-sept"},
		{72, "septante-deux"},
		{78, "septante-huit"},
		{82, "huitante-deux"},
		{84, "huitante-quatre"},
		{89, "huitante-neuf"},
		{92, "nonante-deux"},
		{99, "nonante-neuf"},
		{21, "vingt-et-un"},
		{31, "trente-et-un"},
		{41, "quarante-et-un"},
		{51, "cinquante-et-un"},
		{61, "soixante-et-un"},
		{71, "septante-et-un"},
		{81, "huitante-et-un"},
		{91, "nonante-et-un"},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettres(tc.n); got != tc.want {
				t.Errorf("EnLettres(%d) = %q, want %q", tc.n, got, tc.want)
			}
		})
	}
}
