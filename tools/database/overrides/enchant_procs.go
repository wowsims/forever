package overrides

// Which roll an EnchantProc's Value is.
type RateKind uint8

const (
	RatePPM    RateKind = iota + 1 // Procs per minute, measured against the enchanted weapon's speed.
	RateChance                     // A chance per hit, 0 to 1.
)

func (k RateKind) String() string {
	switch k {
	case RatePPM:
		return "ppm"
	case RateChance:
		return "chance"
	}
	return "unknown rate kind"
}

// A permanent enchant's proc rate, which the game files keep outside the spell data: the slot's spell
// states no chance, or the 100 or 101 sentinel. The generator puts it onto the enchant's effect for
// the spell, where the sim reads it. Reason and Source weigh the same as an Override's.
type EnchantProc struct {
	EnchantID int32
	SpellID   int32
	Kind      RateKind
	Value     float64
	Reason    string
	Source    string // "EV-<n>" (docs/evidence), "tbc-carryover", "vanilla-carryover", "observed", "estimate"
}

var EnchantProcs = []EnchantProc{
	{
		EnchantID: 803,
		SpellID:   13897,
		Kind:      RatePPM,
		Value:     6,
		Reason:    "Fiery Weapon: 13897 states no proc chance, and the tooltip says 'often'",
		Source:    "EV-0130",
	},
	{
		EnchantID: 1900,
		SpellID:   20007,
		Kind:      RatePPM,
		Value:     1,
		Reason:    "Crusader: 20007 states no proc chance, and 458112's 100 is the sentinel beside 'often'; measured on the enchanted hands' landed melee hits",
		Source:    "EV-0135",
	},
	{
		EnchantID: 1898,
		SpellID:   20004,
		Kind:      RatePPM,
		Value:     4,
		Reason: "Lifestealing: 20004 states no proc chance, and the tooltip says 'often'; fitted over all hits of " +
			"one paladin, the seal hits rolling as the sim's do; a log fit not yet validated (EV-0228)",
		Source: "observed",
	},
	{
		EnchantID: 912,
		SpellID:   13907,
		Kind:      RatePPM,
		Value:     1.2, // TODO: Tell procs per minute from a flat chance per hit; EV-0277's weapons from 1.8 s to 2.7 s fit both.
		Reason: "Demonslaying: 13907 states no proc chance; fitted over the landed melee hits on demons of six " +
			"wearers, each demon counted from after its first proc; a log fit not yet validated (EV-0277)",
		Source: "observed",
	},
	{
		EnchantID: 1894,
		SpellID:   20005,
		Kind:      RatePPM,
		Value:     1, // TODO: Tell procs per minute from a flat chance per hit; EV-0250's weapons from 1.6 s to 3.7 s fit both.
		Reason: "Icy Chill: 20005 states no proc chance, and the tooltip says 'often'; fitted over all hits of " +
			"24 wearers, the seal hits rolling as the sim's do; a log fit not yet validated (EV-0250)",
		Source: "observed",
	},
	{
		EnchantID: 8217,
		SpellID:   1248806,
		Kind:      RateChance,
		Value:     0.08, // TODO: Model how the chance falls as the wearer's crit from gear and intellect rises, and how it differs by class (EV-0149).
		Reason: "Revelation: 1248806's 100 is the sentinel; the tooltip says the chance is diminished as the " +
			"wearer's critical strike chance increases, and states no number; the rate is the owner's round " +
			"figure from logs (EV-0129)",
		Source: "observed",
	},
}

// The rate stated for an enchant's proc spell, or nil where none is.
func EnchantProcRate(enchantID int32, spellID int32) *EnchantProc {
	for i := range EnchantProcs {
		if EnchantProcs[i].EnchantID == enchantID && EnchantProcs[i].SpellID == spellID {
			return &EnchantProcs[i]
		}
	}
	return nil
}
