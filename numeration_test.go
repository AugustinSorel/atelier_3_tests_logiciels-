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
		{21, "vingt-et-un"},
		{22, "vingt-deux"},
		{23, "vingt-trois"},
		{24, "vingt-quatre"},
		{25, "vingt-cinq"},
		{26, "vingt-six"},
		{27, "vingt-sept"},
		{28, "vingt-huit"},
		{29, "vingt-neuf"},
		{30, "trente"},
		{31, "trente-et-un"},
		{32, "trente-deux"},
		{33, "trente-trois"},
		{34, "trente-quatre"},
		{35, "trente-cinq"},
		{36, "trente-six"},
		{37, "trente-sept"},
		{38, "trente-huit"},
		{39, "trente-neuf"},
		{40, "quarante"},
		{41, "quarante-et-un"},
		{42, "quarante-deux"},
		{43, "quarante-trois"},
		{44, "quarante-quatre"},
		{45, "quarante-cinq"},
		{46, "quarante-six"},
		{47, "quarante-sept"},
		{48, "quarante-huit"},
		{49, "quarante-neuf"},
		{50, "cinquante"},
		{51, "cinquante-et-un"},
		{52, "cinquante-deux"},
		{53, "cinquante-trois"},
		{54, "cinquante-quatre"},
		{55, "cinquante-cinq"},
		{56, "cinquante-six"},
		{57, "cinquante-sept"},
		{58, "cinquante-huit"},
		{59, "cinquante-neuf"},
		{60, "soixante"},
		{61, "soixante-et-un"},
		{62, "soixante-deux"},
		{63, "soixante-trois"},
		{64, "soixante-quatre"},
		{65, "soixante-cinq"},
		{66, "soixante-six"},
		{67, "soixante-sept"},
		{68, "soixante-huit"},
		{69, "soixante-neuf"},
		{70, "septante"},
		{71, "septante-et-un"},
		{72, "septante-deux"},
		{73, "septante-trois"},
		{74, "septante-quatre"},
		{75, "septante-cinq"},
		{76, "septante-six"},
		{77, "septante-sept"},
		{78, "septante-huit"},
		{79, "septante-neuf"},
		{80, "huitante"},
		{81, "huitante-et-un"},
		{82, "huitante-deux"},
		{83, "huitante-trois"},
		{84, "huitante-quatre"},
		{85, "huitante-cinq"},
		{86, "huitante-six"},
		{87, "huitante-sept"},
		{88, "huitante-huit"},
		{89, "huitante-neuf"},
		{90, "nonante"},
		{91, "nonante-et-un"},
		{92, "nonante-deux"},
		{93, "nonante-trois"},
		{94, "nonante-quatre"},
		{95, "nonante-cinq"},
		{96, "nonante-six"},
		{97, "nonante-sept"},
		{98, "nonante-huit"},
		{99, "nonante-neuf"},
		{100, "cent"},
		{101, "cent un"},
		{110, "cent dix"},
		{111, "cent onze"},
		{116, "cent seize"},
		{117, "cent dix-sept"},
		{119, "cent dix-neuf"},
		{120, "cent vingt"},
		{121, "cent vingt-et-un"},
		{122, "cent vingt-deux"},
		{170, "cent septante"},
		{171, "cent septante-et-un"},
		{180, "cent huitante"},
		{181, "cent huitante-et-un"},
		{190, "cent nonante"},
		{199, "cent nonante-neuf"},
		{201, "deux cent un"},
		{210, "deux cent dix"},
		{216, "deux cent seize"},
		{217, "deux cent dix-sept"},
		{221, "deux cent vingt-et-un"},
		{299, "deux cent nonante-neuf"},
		{301, "trois cent un"},
		{321, "trois cent vingt-et-un"},
		{401, "quatre cent un"},
		{456, "quatre cent cinquante-six"},
		{501, "cinq cent un"},
		{570, "cinq cent septante"},
		{601, "six cent un"},
		{681, "six cent huitante-et-un"},
		{701, "sept cent un"},
		{799, "sept cent nonante-neuf"},
		{801, "huit cent un"},
		{880, "huit cent huitante"},
		{901, "neuf cent un"},
		{991, "neuf cent nonante-et-un"},
		{999, "neuf cent nonante-neuf"},
		{200, "deux cents"},
		{300, "trois cents"},
		{400, "quatre cents"},
		{500, "cinq cents"},
		{600, "six cents"},
		{700, "sept cents"},
		{800, "huit cents"},
		{900, "neuf cents"},
		{1000, "mille"},
		{1001, "mille un"},
		{1010, "mille dix"},
		{1011, "mille onze"},
		{1016, "mille seize"},
		{1017, "mille dix-sept"},
		{1021, "mille vingt-et-un"},
		{1099, "mille nonante-neuf"},
		{1100, "mille cent"},
		{1200, "mille deux cents"},
		{1321, "mille trois cent vingt-et-un"},
		{1999, "mille neuf cent nonante-neuf"},
		{2000, "deux mille"},
		{2001, "deux mille un"},
		{2300, "deux mille trois cents"},
		{3000, "trois mille"},
		{4567, "quatre mille cinq cent soixante-sept"},
		{7000, "sept mille"},
		{8001, "huit mille un"},
		{9000, "neuf mille"},
		{9999, "neuf mille neuf cent nonante-neuf"},
		{10000, "dix mille"},
		{10001, "dix mille un"},
		{10010, "dix mille dix"},
		{10100, "dix mille cent"},
		{10200, "dix mille deux cents"},
		{10321, "dix mille trois cent vingt-et-un"},
		{11000, "onze mille"},
		{16000, "seize mille"},
		{17000, "dix-sept mille"},
		{20000, "vingt mille"},
		{21000, "vingt-et-un mille"},
		{21021, "vingt-et-un mille vingt-et-un"},
		{71000, "septante-et-un mille"},
		{81000, "huitante-et-un mille"},
		{91000, "nonante-et-un mille"},
		{99999, "nonante-neuf mille neuf cent nonante-neuf"},
		{100000, "cent mille"},
		{100001, "cent mille un"},
		{100100, "cent mille cent"},
		{100200, "cent mille deux cents"},
		{101000, "cent un mille"},
		{121000, "cent vingt-et-un mille"},
		{171000, "cent septante-et-un mille"},
		{181000, "cent huitante-et-un mille"},
		{199000, "cent nonante-neuf mille"},
		{201000, "deux cent un mille"},
		{221321, "deux cent vingt-et-un mille trois cent vingt-et-un"},
		{321000, "trois cent vingt-et-un mille"},
		{456789, "quatre cent cinquante-six mille sept cent huitante-neuf"},
		{999000, "neuf cent nonante-neuf mille"},
		{999999, "neuf cent nonante-neuf mille neuf cent nonante-neuf"},
		{200000, "deux cent mille"},
		{300000, "trois cent mille"},
		{400000, "quatre cent mille"},
		{500000, "cinq cent mille"},
		{600000, "six cent mille"},
		{700000, "sept cent mille"},
		{800000, "huit cent mille"},
		{900000, "neuf cent mille"},
		{200001, "deux cent mille un"},
		{200100, "deux cent mille cent"},
		{200200, "deux cent mille deux cents"},
		{200201, "deux cent mille deux cent un"},
		{200321, "deux cent mille trois cent vingt-et-un"},
		{300100, "trois cent mille cent"},
		{300200, "trois cent mille deux cents"},
		{300321, "trois cent mille trois cent vingt-et-un"},
		{900900, "neuf cent mille neuf cents"},
		{900999, "neuf cent mille neuf cent nonante-neuf"},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettres(tc.n); got != tc.want {
				t.Errorf("EnLettres(%d) = %q, want %q", tc.n, got, tc.want)
			}
			options := numeration.Options{Septante: true, Huitante: true, Nonante: true}
			if got := numeration.EnLettresAvecOptions(tc.n, options); got != tc.want {
				t.Errorf("EnLettresAvecOptions(%d, %+v) = %q, want %q", tc.n, options, got, tc.want)
			}
		})
	}
}

func TestSoixanteDix(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "z\u00e9ro"},
		{31, "trente-et-un"},
		{69, "soixante-neuf"},
		{70, "soixante-dix"},
		{71, "soixante-et-onze"},
		{72, "soixante-douze"},
		{73, "soixante-treize"},
		{74, "soixante-quatorze"},
		{75, "soixante-quinze"},
		{76, "soixante-seize"},
		{77, "soixante-dix-sept"},
		{78, "soixante-dix-huit"},
		{79, "soixante-dix-neuf"},
		{80, "huitante"},
		{90, "nonante"},
		{171, "cent soixante-et-onze"},
		{771, "sept cent soixante-et-onze"},
		{71000, "soixante-et-onze mille"},
		{171771, "cent soixante-et-onze mille sept cent soixante-et-onze"},
	}
	options := numeration.Options{Huitante: true, Nonante: true}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettresAvecOptions(tc.n, options); got != tc.want {
				t.Errorf("EnLettresAvecOptions(%d, %+v) = %q, want %q", tc.n, options, got, tc.want)
			}
		})
	}
}

func TestQuatreVingts(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{70, "septante"},
		{79, "septante-neuf"},
		{80, "quatre-vingts"},
		{81, "quatre-vingt-un"},
		{82, "quatre-vingt-deux"},
		{83, "quatre-vingt-trois"},
		{84, "quatre-vingt-quatre"},
		{85, "quatre-vingt-cinq"},
		{86, "quatre-vingt-six"},
		{87, "quatre-vingt-sept"},
		{88, "quatre-vingt-huit"},
		{89, "quatre-vingt-neuf"},
		{90, "nonante"},
		{180, "cent quatre-vingts"},
		{280, "deux cent quatre-vingts"},
		{80000, "quatre-vingt mille"},
		{80080, "quatre-vingt mille quatre-vingts"},
		{81000, "quatre-vingt-un mille"},
		{180000, "cent quatre-vingt mille"},
		{280000, "deux cent quatre-vingt mille"},
		{280080, "deux cent quatre-vingt mille quatre-vingts"},
		{280280, "deux cent quatre-vingt mille deux cent quatre-vingts"},
	}
	options := numeration.Options{Septante: true, Nonante: true}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettresAvecOptions(tc.n, options); got != tc.want {
				t.Errorf("EnLettresAvecOptions(%d, %+v) = %q, want %q", tc.n, options, got, tc.want)
			}
		})
	}
}

func TestQuatreVingtDix(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{70, "septante"},
		{80, "huitante"},
		{90, "quatre-vingt-dix"},
		{91, "quatre-vingt-onze"},
		{92, "quatre-vingt-douze"},
		{93, "quatre-vingt-treize"},
		{94, "quatre-vingt-quatorze"},
		{95, "quatre-vingt-quinze"},
		{96, "quatre-vingt-seize"},
		{97, "quatre-vingt-dix-sept"},
		{98, "quatre-vingt-dix-huit"},
		{99, "quatre-vingt-dix-neuf"},
		{199, "cent quatre-vingt-dix-neuf"},
		{999, "neuf cent quatre-vingt-dix-neuf"},
		{91000, "quatre-vingt-onze mille"},
		{991991, "neuf cent quatre-vingt-onze mille neuf cent quatre-vingt-onze"},
		{999999, "neuf cent quatre-vingt-dix-neuf mille neuf cent quatre-vingt-dix-neuf"},
	}
	options := numeration.Options{Septante: true, Huitante: true}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettresAvecOptions(tc.n, options); got != tc.want {
				t.Errorf("EnLettresAvecOptions(%d, %+v) = %q, want %q", tc.n, options, got, tc.want)
			}
		})
	}
}

func TestOptionsIndependantes(t *testing.T) {
	cases := []struct {
		options numeration.Options
		want    [6]string
	}{
		{numeration.Options{}, [6]string{
			"soixante-dix", "soixante-et-onze", "quatre-vingts", "quatre-vingt-un", "quatre-vingt-dix", "quatre-vingt-onze",
		}},
		{numeration.Options{Septante: true}, [6]string{
			"septante", "septante-et-un", "quatre-vingts", "quatre-vingt-un", "quatre-vingt-dix", "quatre-vingt-onze",
		}},
		{numeration.Options{Huitante: true}, [6]string{
			"soixante-dix", "soixante-et-onze", "huitante", "huitante-et-un", "quatre-vingt-dix", "quatre-vingt-onze",
		}},
		{numeration.Options{Nonante: true}, [6]string{
			"soixante-dix", "soixante-et-onze", "quatre-vingts", "quatre-vingt-un", "nonante", "nonante-et-un",
		}},
		{numeration.Options{Septante: true, Huitante: true}, [6]string{
			"septante", "septante-et-un", "huitante", "huitante-et-un", "quatre-vingt-dix", "quatre-vingt-onze",
		}},
		{numeration.Options{Septante: true, Nonante: true}, [6]string{
			"septante", "septante-et-un", "quatre-vingts", "quatre-vingt-un", "nonante", "nonante-et-un",
		}},
		{numeration.Options{Huitante: true, Nonante: true}, [6]string{
			"soixante-dix", "soixante-et-onze", "huitante", "huitante-et-un", "nonante", "nonante-et-un",
		}},
		{numeration.Options{Septante: true, Huitante: true, Nonante: true}, [6]string{
			"septante", "septante-et-un", "huitante", "huitante-et-un", "nonante", "nonante-et-un",
		}},
	}
	for i, tc := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			for j, n := range [...]int{70, 71, 80, 81, 90, 91} {
				if got := numeration.EnLettresAvecOptions(n, tc.options); got != tc.want[j] {
					t.Errorf("EnLettresAvecOptions(%d, %+v) = %q, want %q", n, tc.options, got, tc.want[j])
				}
			}
		})
	}
}

func TestFormesFrancaises(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{200200, "deux cent mille deux cents"},
		{80080, "quatre-vingt mille quatre-vingts"},
		{280280, "deux cent quatre-vingt mille deux cent quatre-vingts"},
		{717180, "sept cent dix-sept mille cent quatre-vingts"},
		{771891, "sept cent soixante-et-onze mille huit cent quatre-vingt-onze"},
		{780780, "sept cent quatre-vingt mille sept cent quatre-vingts"},
		{808080, "huit cent huit mille quatre-vingts"},
		{999999, "neuf cent quatre-vingt-dix-neuf mille neuf cent quatre-vingt-dix-neuf"},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettresAvecOptions(tc.n, numeration.Options{}); got != tc.want {
				t.Errorf("EnLettresAvecOptions(%d, Options{}) = %q, want %q", tc.n, got, tc.want)
			}
		})
	}
}
