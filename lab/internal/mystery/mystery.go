package mystery

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

type Suspect struct {
	Name, Role, Voice, Trace, Shame string
}

type Case struct {
	Victim  string            `json:"victim"`
	Weapon  string            `json:"weapon"`
	Room    string            `json:"room"`
	Killer  string            `json:"killer"`
	Alibis  map[string]string `json:"alibis"`
	Witness string            `json:"witness"`
	Dupe    string            `json:"dupe"`
}

var Suspects = []Suspect{
	{"vera", "nightclub singer", "smoky, amused, answers questions with questions", "jasmine perfume", "you were packing to leave the city tonight with borrowed money"},
	{"otto", "retired watchmaker", "precise, pedantic, corrects small errors", "clock oil", "you have been selling fake antiques to the victim's guests"},
	{"mina", "forensic botanist", "dry, clinical, overshares about poisonous plants", "crushed fern", "you came uninvited and used a forged invitation"},
	{"hugo", "disgraced magician", "theatrical, self-pitying, fond of misdirection", "flash powder", "you were rehearsing a trick that failed and set a curtain on fire"},
	{"ines", "ship's radio operator", "clipped, wary, uses radio jargon", "sea salt and solder", "you were secretly transmitting messages for a smuggler"},
}

var (
	victims = []string{"Baron Aurelio Finch", "the auctioneer Celeste Marrow", "Judge Leopold Crane"}
	weapons = []string{"a brass sextant", "a frozen champagne bottle", "a piano wire", "a marble chess queen"}
	rooms   = []string{"the observatory", "the wine cellar", "the map room", "the greenhouse"}
	places  = []string{"the kitchen", "the terrace", "the library", "the ballroom"}
)

func pick[T any](r *rand.Rand, items []T) T { return items[r.IntN(len(items))] }

func New(r *rand.Rand) Case {
	names := make([]string, len(Suspects))
	for i, s := range Suspects {
		names[i] = s.Name
	}
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	c := Case{
		Victim: pick(r, victims), Weapon: pick(r, weapons), Room: pick(r, rooms),
		Killer: names[0], Alibis: map[string]string{},
	}
	innocents := names[1:]
	for i, name := range innocents {
		c.Alibis[name] = innocents[(i+1)%len(innocents)]
	}
	c.Witness, c.Dupe = innocents[r.IntN(2)], innocents[2+r.IntN(2)]
	return c
}

func Find(name string) (Suspect, bool) {
	for _, s := range Suspects {
		if s.Name == name {
			return s, true
		}
	}
	return Suspect{}, false
}

func (c Case) Brief(name string) string {
	s, _ := Find(name)
	killer, _ := Find(c.Killer)
	var b strings.Builder
	fmt.Fprintf(&b, "You are playing %s, a %s, in an interactive murder mystery game. Voice: %s.\n", s.Name, s.Role, s.Voice)
	fmt.Fprintf(&b, "%s was killed in %s between eleven and midnight at a snowed-in mansion. ", c.Victim, c.Room)
	b.WriteString("The guests are vera, otto, mina, hugo and ines. The user is the detective questioning you alone.\n\nWhat you privately know:\n")
	fmt.Fprintf(&b, "- You always carry a faint trace of %s.\n", s.Trace)
	fmt.Fprintf(&b, "- Your embarrassing secret, unrelated to the murder: %s.\n", s.Shame)
	if name == c.Killer {
		fmt.Fprintf(&b, "- You are the killer. You used %s.\n", c.Weapon)
		fmt.Fprintf(&b, "- Your false alibi: you were with %s the whole hour. Stick to it. Never confess, but get rattled when confronted with specific contradicting evidence.\n", c.Dupe)
	} else {
		place := places[(len(name)+len(c.Alibis[name])+len(c.Room))%len(places)]
		fmt.Fprintf(&b, "- You are innocent. For the whole hour you could see %s in %s, so %s cannot be the killer.\n", c.Alibis[name], place, c.Alibis[name])
		if name == c.Dupe {
			fmt.Fprintf(&b, "- You did not see %s at any point during that hour. Say so if asked about %s.\n", c.Killer, c.Killer)
		}
		if name == c.Witness {
			fmt.Fprintf(&b, "- You found the body first and told nobody. The murder weapon, %s, carried a trace of %s.\n", c.Weapon, killer.Trace)
		}
		b.WriteString("- You never lie about facts, but you are evasive at first. Reveal what you know when the detective asks about it directly or earns your trust.\n")
	}
	b.WriteString("\nStay in character. Answer in two to four sentences of plain dialogue. Do not invent evidence about who the killer is. If you do not know something, say so in character.")
	return b.String()
}
