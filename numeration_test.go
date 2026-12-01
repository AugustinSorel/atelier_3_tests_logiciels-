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
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.n), func(t *testing.T) {
			if got := numeration.EnLettres(tc.n); got != tc.want {
				t.Errorf("EnLettres(%d) = %q, want %q", tc.n, got, tc.want)
			}
		})
	}
}
