package core

import "testing"

func TestClassFlagsMatches(t *testing.T) {
	cases := []struct {
		name string
		a    ClassFlags
		b    ClassFlags
		want bool
	}{
		{"same word overlaps", ClassFlags{Family: 11, Mask: [4]uint32{0x3}}, ClassFlags{Family: 11, Mask: [4]uint32{0x2}}, true},
		{"later word overlaps", ClassFlags{Family: 11, Mask: [4]uint32{0, 0, 0x40}}, ClassFlags{Family: 11, Mask: [4]uint32{0, 0, 0x60}}, true},
		{"same family, disjoint bits", ClassFlags{Family: 11, Mask: [4]uint32{0x1}}, ClassFlags{Family: 11, Mask: [4]uint32{0x2}}, false},
		{"same bits, other family", ClassFlags{Family: 11, Mask: [4]uint32{0x3}}, ClassFlags{Family: 6, Mask: [4]uint32{0x3}}, false},
		{"bits in different words", ClassFlags{Family: 11, Mask: [4]uint32{0x1}}, ClassFlags{Family: 11, Mask: [4]uint32{0, 0x1}}, false},
		{"against a zero set", ClassFlags{Family: 11, Mask: [4]uint32{0x3}}, ClassFlags{}, false},
	}

	for _, tc := range cases {
		if got := tc.a.Matches(tc.b); got != tc.want {
			t.Errorf("%s: Matches() = %v, want %v", tc.name, got, tc.want)
		}
		if got := tc.b.Matches(tc.a); got != tc.want {
			t.Errorf("%s: reversed Matches() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
