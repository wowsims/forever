package printer

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sync"

	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/tools/modroot"
)

// Where a spell id sits in a class file's ladders: the package, the field name the generator gave the
// family, and the call that reaches this rank of it.
type ladderRef struct {
	pkg   string
	field string
	call  string
}

func (r ladderRef) String() string {
	return fmt.Sprintf("%s spellData.%s.%s", r.pkg, r.field, r.call)
}

// One generated ladder, built the way the class file builds it: the ids its constructor names and the
// Ladder that constructor answers, or the panic it answered with instead.
type ladderFamily struct {
	pkg    string
	field  string
	talent bool
	ids    []int32
	ladder spelldata.Ladder
	err    error
}

func (f *ladderFamily) key() string {
	return f.pkg + "/" + f.field
}

var (
	loadLadders sync.Once
	ladderIndex = map[int32][]ladderRef{}
	familyIndex = map[string]*ladderFamily{}
	// The field names every class states a ladder under.
	familyFields = map[string]bool{}
)

// The ladder calls that reach this id, in package and field order. A file that does not parse states
// no ladder and answers nothing: another session editing a class package must not stop the
// printer.
func ladderRefs(id int32) []string {
	loadLadders.Do(scanLadders)

	refs := ladderIndex[id]
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		out = append(out, ref.String())
	}
	return out
}

// Every ladder the generated class files state, keyed `<package>/<field>`.
func ladderFamilies() map[string]*ladderFamily {
	loadLadders.Do(scanLadders)
	return familyIndex
}

// Every `spelldata.Ranked(...)` and `spelldata.Talent(...)` in the generated class files, read as
// source rather than through an import: tools/spelldata must not depend on a class package.
func scanLadders() {
	root, err := modroot.Find()
	if err != nil {
		return
	}

	families, _ := readLadders(root)
	for _, family := range families {
		familyIndex[family.key()] = family
		familyFields[family.field] = true
		for id, call := range family.refs() {
			ladderIndex[id] = append(ladderIndex[id], ladderRef{pkg: family.pkg, field: family.field, call: call})
		}
	}
}

func RankedSpellIDs(root string) (map[string][]int32, error) {
	families, err := readLadders(root)
	if err != nil {
		return nil, err
	}
	ranks := make(map[string][]int32)
	for _, family := range families {
		if family.talent {
			continue
		}
		key := family.key()
		if family.err != nil {
			return nil, fmt.Errorf("%s: %w", key, family.err)
		}
		if _, exists := ranks[key]; exists {
			return nil, fmt.Errorf("duplicate spell ladder %s", key)
		}
		ranks[key] = family.ids
	}
	return ranks, nil
}

func readLadders(root string) ([]*ladderFamily, error) {
	files, err := filepath.Glob(filepath.Join(root, "sim", "*", "spell_data_auto_gen.go"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no generated class spell data under %s", root)
	}

	var families []*ladderFamily
	var errs []error
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for node := range ast.Preorder(file) {
			kv, ok := node.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			field, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			if family := newLadderFamily(file.Name.Name, field.Name, kv.Value); family != nil {
				families = append(families, family)
			} else if call, ok := kv.Value.(*ast.CallExpr); ok {
				if name, _ := pkgSelector(call.Fun, "spelldata"); name == "Ranked" {
					errs = append(errs, fmt.Errorf("%s: invalid ranks for %s", path, field.Name))
				}
			}
		}
	}
	return families, errors.Join(errs...)
}

// The family a `spelldata.Ranked(ids...)` or `spelldata.Talent(id, ranks)` states, or nil for any other
// value and for arguments that are not the constants the generator writes.
func newLadderFamily(pkg, field string, value ast.Expr) *ladderFamily {
	call, ok := value.(*ast.CallExpr)
	if !ok {
		return nil
	}
	constructor, ok := pkgSelector(call.Fun, "spelldata")
	if !ok {
		return nil
	}

	args := make([]int32, 0, len(call.Args))
	for _, arg := range call.Args {
		n, err := evalInt(arg)
		if err != nil {
			return nil
		}
		args = append(args, int32(n))
	}

	family := &ladderFamily{pkg: pkg, field: field}
	switch {
	case constructor == "Talent" && len(args) == 2 && args[1] > 0:
		family.talent, family.ids = true, args[:1]
		family.ladder, family.err = buildLadder(func() spelldata.Ladder { return spelldata.Talent(args[0], args[1]) })
	case constructor == "Ranked" && len(args) > 0:
		family.ids = args
		family.ladder, family.err = buildLadder(func() spelldata.Ladder { return spelldata.Ranked(args...) })
	default:
		return nil
	}
	return family
}

// Ranked and Talent panic on a spell the store does not carry and on a curve whose rank count
// disagrees with the talent's, and that panic is answered as an error.
func buildLadder(build func() spelldata.Ladder) (ladder spelldata.Ladder, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return build(), nil
}

// How a class file names each of the ladder's ids. A rank below the top is named by its own id rather
// than by position. A talent's ranks are one spell, named by rank number.
func (f *ladderFamily) refs() map[int32]string {
	if f.talent {
		return map[int32]string{f.ids[0]: fmt.Sprintf("Rank(n), n up to %d", f.ladder.Len())}
	}
	out := map[int32]string{}
	for i, id := range f.ids {
		out[id] = fmt.Sprintf("ByID(%d)", id)
		if i == len(f.ids)-1 {
			out[id] = "Highest()"
		}
	}
	return out
}
