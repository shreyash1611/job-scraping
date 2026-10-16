package scraper

import "testing"

func TestEveryRegistrationHasAGroup(t *testing.T) {
	counts := map[int]int{}
	seen := map[string]bool{}
	for _, reg := range Registry() {
		if reg.Slug == "" {
			t.Fatal("registration with empty slug")
		}
		if seen[reg.Slug] {
			t.Errorf("duplicate slug %q", reg.Slug)
		}
		seen[reg.Slug] = true
		if reg.Group < GroupCore || reg.Group > GroupBlockchain {
			t.Errorf("%s has group %d, want 1-6", reg.Slug, reg.Group)
		}
		counts[reg.Group]++
	}
	if counts[GroupCore] == 0 || counts[GroupEnterprise] == 0 || counts[GroupProduct] == 0 || counts[GroupIndia] == 0 || counts[GroupQuant] == 0 || counts[GroupBlockchain] == 0 {
		t.Errorf("a group is empty: %+v", counts)
	}
	t.Logf("core=%d enterprise=%d product=%d india=%d quant=%d blockchain=%d", counts[GroupCore], counts[GroupEnterprise], counts[GroupProduct], counts[GroupIndia], counts[GroupQuant], counts[GroupBlockchain])
}
