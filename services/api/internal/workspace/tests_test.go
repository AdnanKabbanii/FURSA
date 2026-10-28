package workspace

import "testing"

func TestParseTarget(t *testing.T) {
	cases := []struct {
		in   string
		k, n int
	}{
		{"3 of 15 owners pay a deposit", 3, 15},
		{"٣ من ١٠ مطاعم يدفعون عربوناً", 3, 10},
		{"4 من أصل 20 يشترون", 4, 20},
		{"Half report a loss", 0, 0},
		{"20 of 5 pay", 0, 0},
	}
	for _, c := range cases {
		if k, n := ParseTarget(c.in); k != c.k || n != c.n {
			t.Errorf("ParseTarget(%q) = %d, %d; want %d, %d", c.in, k, n, c.k, c.n)
		}
	}
}
