package stats

import (
	"fmt"
	"iter"
	"math"
	"math/bits"
	"strings"
)

// A set of stats, one bit for each.
type StatSet uint64

var _ [64 - SimStatsLen]struct{} // Every stat has its bit in a StatSet.

const allStats = StatSet(1)<<SimStatsLen - 1

type depKind byte

const (
	addScaled       depKind = iota // dst += src × amount
	addFloored                     // dst += floor(src) × amount, for an attribute src: the game reads attributes whole.
	addStepped                     // dst += floor(src / step) × step × amount
	addUnmultiplied                // dst += src, outside dst's multipliers
	multiply                       // dst ×= amount
)

type StatDependency struct {
	kind    depKind
	src     Stat
	dst     Stat
	amount  float64
	step    float64
	dynamic bool
	enabled bool
}

func newStatDependency(src Stat, dst Stat, amount float64) *StatDependency {
	if src == dst {
		panic("For same-stat dependencies, use MultiplyStat instead!")
	}
	kind := addScaled
	if isFlooredGameStat[src] {
		kind = addFloored
	}
	return &StatDependency{kind: kind, src: src, dst: dst, amount: amount, enabled: true}
}

func (sd StatDependency) String() string {
	if sd.kind == multiply {
		return fmt.Sprintf("%s *= %0.2f", sd.src.StatName(), sd.amount)
	} else {
		return fmt.Sprintf("%s += %s * %0.2f", sd.dst.StatName(), sd.src.StatName(), sd.amount)
	}
}

func (dep *StatDependency) term(total *Stats) float64 {
	switch dep.kind {
	case addFloored:
		return math.Floor(total[dep.src]) * dep.amount
	case addStepped:
		return math.Floor(total[dep.src]/dep.step) * dep.step * dep.amount
	case addUnmultiplied:
		return total[dep.src]
	}
	return total[dep.src] * dep.amount
}

// A stat's total from its own value: the terms add one by one in order, then each multiplier scales all but
// the unmultiplied terms.
type formula struct {
	terms       []*StatDependency
	multipliers []*StatDependency
}

func (f *formula) eval(own float64, total *Stats) float64 {
	v, unmultiplied := own, 0.0
	for _, dep := range f.terms {
		if dep.enabled {
			t := dep.term(total)
			v += t
			if dep.kind == addUnmultiplied {
				unmultiplied += t
			}
		}
	}
	for _, dep := range f.multipliers {
		if dep.enabled {
			v = (v-unmultiplied)*dep.amount + unmultiplied
		}
	}
	return v
}

// Manages dependencies between stats.
type StatDependencyManager struct {
	deps      []*StatDependency // As added.
	formulas  [SimStatsLen]formula
	order     []Stat              // Every stat after the stats its formula reads.
	rank      [SimStatsLen]byte   // Each stat's position in order.
	readers   [SimStatsLen]uint64 // By rank, the ranks of the stats whose formulas read it.
	stale     StatSet             // Stats whose formulas changed since UpdateStats last ran.
	finalized bool
}

func NewStatDependencyManager() StatDependencyManager {
	return StatDependencyManager{}
}

func (sdm *StatDependencyManager) add(dep *StatDependency) *StatDependency {
	if sdm.IsFinalized() {
		panic("StatDependencyManager already finalized!")
	}
	sdm.deps = append(sdm.deps, dep)
	return dep
}

func (sdm *StatDependencyManager) AddStatDependency(src Stat, dst Stat, amount float64) {
	sdm.add(newStatDependency(src, dst, amount))
}

// Adds amount of dst per point of src, counting src in whole steps of step
// points only.
func (sdm *StatDependencyManager) AddFlooredStatDependency(src Stat, dst Stat, step float64, amount float64) {
	dep := sdm.add(newStatDependency(src, dst, amount))
	dep.kind, dep.step = addStepped, step
}

// Adds all of src to dst after dst's own multipliers, which scale the rest of dst and leave src's
// share whole. Every dependency that reads dst counts all of it.
func (sdm *StatDependencyManager) AddUnmultipliedStatDependency(src Stat, dst Stat) {
	sdm.add(newStatDependency(src, dst, 1)).kind = addUnmultiplied
}

func (sdm *StatDependencyManager) MultiplyStat(s Stat, amount float64) {
	sdm.add(&StatDependency{kind: multiply, src: s, dst: s, amount: amount, enabled: true})
}

func (sdm *StatDependencyManager) NewDynamicStatDependency(src Stat, dst Stat, amount float64) *StatDependency {
	dep := sdm.add(newStatDependency(src, dst, amount))
	dep.dynamic, dep.enabled = true, false
	return dep
}

func (sdm *StatDependencyManager) NewDynamicMultiplyStat(s Stat, amount float64) *StatDependency {
	return sdm.add(&StatDependency{kind: multiply, src: s, dst: s, amount: amount, dynamic: true})
}

// Builds each stat's formula and orders the stats so each follows those its formula reads. The order of
// the terms fixes the float result: by source in that order, and of one source the dynamic, stepped and
// unmultiplied ones as added, then the rest summed. The multipliers are the dynamic ones as added, then the
// rest as one product.
func (sdm *StatDependencyManager) compile() {
	var readers, reads [SimStatsLen]StatSet
	for _, dep := range sdm.deps {
		if dep.kind != multiply {
			readers[dep.src] |= 1 << dep.dst
			reads[dep.dst] |= 1 << dep.src
		}
	}
	sdm.order = topologicalOrder(reads)
	for r, s := range sdm.order {
		sdm.rank[s] = byte(r)
	}
	for _, s := range sdm.order {
		sdm.readers[sdm.rank[s]] = 0
		for d := range readers[s].All() {
			sdm.readers[sdm.rank[s]] |= 1 << sdm.rank[d]
		}
	}

	sdm.formulas = [SimStatsLen]formula{}
	product := [SimStatsLen]float64{}
	for s := range product {
		product[s] = 1
	}
	for _, dep := range sdm.deps {
		if dep.kind != multiply {
			continue
		}
		f := &sdm.formulas[dep.dst]
		if dep.dynamic {
			f.multipliers = append(f.multipliers, dep)
		} else {
			product[dep.dst] *= dep.amount
		}
	}
	for _, src := range sdm.order {
		var sum [SimStatsLen]float64
		for _, dep := range sdm.deps {
			if dep.src != src || dep.kind == multiply {
				continue
			}
			if dep.dynamic || dep.kind == addStepped || dep.kind == addUnmultiplied {
				sdm.formulas[dep.dst].terms = append(sdm.formulas[dep.dst].terms, dep)
			} else {
				sum[dep.dst] += dep.amount
			}
		}
		for dst := range readers[src].All() {
			if sum[dst] != 0 {
				sdm.formulas[dst].terms = append(sdm.formulas[dst].terms, newStatDependency(src, dst, sum[dst]))
			}
		}
	}
	for s := range sdm.formulas {
		if product[s] != 1 {
			sdm.formulas[s].multipliers = append(sdm.formulas[s].multipliers,
				&StatDependency{kind: multiply, src: Stat(s), dst: Stat(s), amount: product[s], enabled: true})
		}
	}
	sdm.stale = allStats
}

// The stats, each after those it reads, the lowest first where several could go next.
func topologicalOrder(reads [SimStatsLen]StatSet) []Stat {
	order := make([]Stat, 0, SimStatsLen)
	var done StatSet
	for len(order) < int(SimStatsLen) {
		next := Stat(SimStatsLen)
		for s := range (allStats &^ done).All() {
			if reads[s]&^done == 0 {
				next = s
				break
			}
		}
		if next == SimStatsLen {
			var names []string
			for s := range (allStats &^ done).All() {
				names = append(names, s.StatName())
			}
			panic("Stat dependency cycle among: " + strings.Join(names, ", "))
		}
		order = append(order, next)
		done |= 1 << next
	}
	return order
}

// The stats in the set, lowest first.
func (set StatSet) All() iter.Seq[Stat] {
	return func(yield func(Stat) bool) {
		for rest := set; rest != 0; rest &= rest - 1 {
			if !yield(Stat(bits.TrailingZeros64(uint64(rest)))) {
				return
			}
		}
	}
}

func (sdm *StatDependencyManager) FinalizeStatDeps() {
	if sdm.IsFinalized() {
		panic("StatDependencyManager already finalized!")
	}
	sdm.compile()
	sdm.finalized = true
}

func (sdm *StatDependencyManager) ResetStatDeps() {
	for _, dep := range sdm.deps {
		if dep.dynamic {
			dep.enabled = false
		}
	}
	sdm.stale = allStats
}

func (sdm *StatDependencyManager) IsFinalized() bool {
	return sdm.finalized
}

// ApplyStatDependenciesInPlace is ApplyStatDependencies without copying the array.
func (sdm *StatDependencyManager) ApplyStatDependenciesInPlace(s *Stats) {
	for _, k := range sdm.order {
		s[k] = sdm.formulas[k].eval(s[k], s)
	}
}

func (sdm *StatDependencyManager) ApplyStatDependencies(s Stats) Stats {
	sdm.ApplyStatDependenciesInPlace(&s)
	return s
}

func (sdm *StatDependencyManager) SortAndApplyStatDependencies(s Stats) Stats {
	sdm.compile()
	return sdm.ApplyStatDependencies(s)
}

// Recomputes in total, from own, the stats in dirty, those whose formulas changed since the last update
// and every stat that reads them, and returns the stats it recomputed. The rest of total must hold
// ApplyStatDependencies(own) already.
func (sdm *StatDependencyManager) UpdateStats(dirty StatSet, own *Stats, total *Stats) StatSet {
	var pending uint64
	for s := range (dirty | sdm.stale).All() {
		pending |= 1 << sdm.rank[s]
	}
	sdm.stale = 0
	var updated StatSet
	for ; pending != 0; pending &= pending - 1 {
		r := bits.TrailingZeros64(pending)
		s := sdm.order[r]
		total[s] = sdm.formulas[s].eval(own[s], total)
		updated |= 1 << s
		pending |= sdm.readers[r]
	}
	return updated
}

// The coefficient of the first enabled dependency from src to dst.
func (sdm *StatDependencyManager) GetStatDependencyCoeff(src, dst Stat) float64 {
	deps := sdm.formulas[dst].terms
	if src == dst {
		deps = sdm.formulas[dst].multipliers
	}
	for _, dep := range deps {
		if dep.enabled && dep.src == src {
			return dep.amount
		}
	}
	return 0
}

// Returns whether the state changed.
func (sdm *StatDependencyManager) EnableDynamicStatDep(dep *StatDependency) bool {
	return sdm.setEnabled(dep, true)
}

// Returns whether the state changed.
func (sdm *StatDependencyManager) DisableDynamicStatDep(dep *StatDependency) bool {
	return sdm.setEnabled(dep, false)
}

func (sdm *StatDependencyManager) setEnabled(dep *StatDependency, enabled bool) bool {
	if dep.enabled == enabled {
		return false
	}
	dep.enabled = enabled
	sdm.stale |= 1 << dep.dst
	return true
}

// Sets a dynamic dependency's amount.
func (sdm *StatDependencyManager) UpdateDynamicStatDep(dep *StatDependency, amount float64) {
	dep.amount = amount
	sdm.stale |= 1 << dep.dst
}
