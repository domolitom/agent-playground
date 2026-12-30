package mystery

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func TestEveryCaseIsSolvable(t *testing.T) {
	killers := map[string]int{}
	for seed := range uint64(2000) {
		c := New(rand.New(rand.NewPCG(seed, 7)))
		killers[c.Killer]++
		cleared := map[string]bool{}
		for witness, cleared_ := range c.Alibis {
			if witness == cleared_ || witness == c.Killer {
				t.Fatalf("seed %d: bad alibi %s -> %s", seed, witness, cleared_)
			}
			cleared[cleared_] = true
		}
		if len(cleared) != len(Suspects)-1 || cleared[c.Killer] {
			t.Fatalf("seed %d: alibis do not isolate the killer: %+v", seed, c)
		}
		if c.Witness == c.Killer || c.Dupe == c.Killer || c.Witness == c.Dupe {
			t.Fatalf("seed %d: bad roles: %+v", seed, c)
		}
	}
	for _, s := range Suspects {
		if killers[s.Name] < 300 {
			t.Errorf("%s is almost never the killer: %d", s.Name, killers[s.Name])
		}
	}
}

func TestBriefsDoNotLeakTheKiller(t *testing.T) {
	c := New(rand.New(rand.NewPCG(1, 2)))
	for _, s := range Suspects {
		brief := c.Brief(s.Name)
		if got := strings.Contains(brief, "You are the killer"); got != (s.Name == c.Killer) {
			t.Errorf("%s: killer line present = %v", s.Name, got)
		}
		if s.Name != c.Killer && s.Name != c.Dupe && strings.Count(brief, c.Killer) != 1 {
			t.Errorf("%s: brief names the killer outside the guest list", s.Name)
		}
	}
}
