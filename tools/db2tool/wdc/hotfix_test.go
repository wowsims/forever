package wdc

import (
	"encoding/binary"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wowsims/forever/tools/db2tool/dbd"
)

// The two table hashes ApplyHotfixes special-cases are known constants, so they
// pin the SStrHash port without needing any game files data.
func TestSStrHashKnownTableHashes(t *testing.T) {
	cases := map[string]uint32{
		"TACTKEY":       0xDF2F53CF,
		"BROADCASTTEXT": 0x021826BB,
	}
	for name, want := range cases {
		if got := SStrHash(name); got != want {
			t.Errorf("SStrHash(%q) = 0x%08X, want 0x%08X", name, got, want)
		}
	}
	// Uppercase before hashing, because the hash is case-sensitive and the lowercase form
	// is a different value.
	if SStrHash("tactkey") == SStrHash("TACTKEY") {
		t.Error("SStrHash is unexpectedly case-insensitive")
	}
	if SStrHash("") != 0x7fed7fed {
		t.Errorf("SStrHash(\"\") = 0x%08X, want the 0x7fed7fed seed", SStrHash(""))
	}
}

// xfthEntry builds one DBCache record: per-entry magic, the 28-byte header, then
// the payload.
func xfthEntry(pushID int32, tableHash uint32, recordID int32, status byte, data []byte) []byte {
	return xfthRegionEntry(1, pushID, tableHash, recordID, status, data)
}

func xfthRegionEntry(region, pushID int32, tableHash uint32, recordID int32, status byte, data []byte) []byte {
	b := make([]byte, 0, 32+len(data))
	b = append(b, []byte(hotfixMagic)...)
	var hdr [28]byte
	binary.LittleEndian.PutUint32(hdr[0:], uint32(region))
	binary.LittleEndian.PutUint32(hdr[4:], uint32(pushID))
	binary.LittleEndian.PutUint32(hdr[8:], 42) // UniqueID
	binary.LittleEndian.PutUint32(hdr[12:], tableHash)
	binary.LittleEndian.PutUint32(hdr[16:], uint32(recordID))
	binary.LittleEndian.PutUint32(hdr[20:], uint32(len(data)))
	hdr[24] = status
	b = append(b, hdr[:]...)
	return append(b, data...)
}

func xfthFile(version, build int32, entries ...[]byte) []byte {
	buf := make([]byte, 44)
	copy(buf, hotfixMagic)
	binary.LittleEndian.PutUint32(buf[4:], uint32(version))
	binary.LittleEndian.PutUint32(buf[8:], uint32(build))
	// buf[12:44] is the v>=5 32-byte hash, skipped by the parser.
	for _, e := range entries {
		buf = append(buf, e...)
	}
	return buf
}

func TestParseHotfixV9(t *testing.T) {
	const build = 68571
	raw := xfthFile(9, build,
		xfthEntry(100, 0xAABBCCDD, 7, 1, []byte{1, 2, 3, 4}),
		xfthEntry(101, 0xAABBCCDD, 8, 0, nil), // delete: status 0, no payload
	)

	h, err := parseHotfix(raw)
	if err != nil {
		t.Fatal(err)
	}
	if h.Version != 9 || h.BuildID != build {
		t.Fatalf("header = version %d build %d, want 9 / %d", h.Version, h.BuildID, build)
	}
	if len(h.records) != 2 {
		t.Fatalf("parsed %d records, want 2", len(h.records))
	}

	first := h.records[0]
	if first.PushID != 100 || first.TableHash != 0xAABBCCDD || first.RecordID != 7 {
		t.Errorf("first record = %+v", first)
	}
	if !first.IsValid {
		t.Error("status byte 1 must parse as valid")
	}
	if first.DataSize != 4 || string(first.Data) != "\x01\x02\x03\x04" {
		t.Errorf("first payload = %v (size %d), want 4 bytes 1..4", first.Data, first.DataSize)
	}
	if h.records[1].IsValid {
		t.Error("status byte 0 must parse as invalid")
	}
	if h.records[1].DataSize != 0 {
		t.Errorf("second DataSize = %d, want 0", h.records[1].DataSize)
	}
}

// The payload must be capped so a later append cannot reach into the following
// record's bytes.
func TestParseHotfixPayloadIsCapped(t *testing.T) {
	raw := xfthFile(9, 1,
		xfthEntry(1, 0x1, 1, 1, []byte{9, 9}),
		xfthEntry(2, 0x1, 2, 1, []byte{7, 7}),
	)
	h, err := parseHotfix(raw)
	if err != nil {
		t.Fatal(err)
	}
	_ = append(h.records[0].Data, 0xff)
	if h.records[1].Data[0] != 7 {
		t.Errorf("appending to record 0's payload corrupted record 1: %v", h.records[1].Data)
	}
}

func TestParseHotfixRejectsBadInput(t *testing.T) {
	badMagic := xfthFile(9, 1)
	copy(badMagic, "ZZZZ")

	tests := map[string][]byte{
		"short header":     []byte("XFT"),
		"bad magic":        badMagic,
		"truncated ext":    append([]byte(hotfixMagic), 0x09, 0, 0, 0, 0x01, 0, 0, 0),
		"bad entry magic":  append(xfthFile(9, 1), []byte("NOPE????")...),
		"truncated data":   append(xfthFile(9, 1), xfthEntry(1, 0x1, 1, 1, []byte{1, 2, 3, 4})[:34]...),
		"unsupported ver8": xfthFile(8, 1),
	}

	for name, raw := range tests {
		if _, err := parseHotfix(raw); err == nil {
			t.Errorf("%s: expected an error, got nil", name)
		}
	}
}

// Records with an unsupported DataSize must not be silently accepted: a
// negative size would otherwise index backwards.
func TestParseHotfixRejectsNegativeDataSize(t *testing.T) {
	e := xfthEntry(1, 0x1, 1, 1, nil)
	binary.LittleEndian.PutUint32(e[4+20:], 0xFFFFFFFF) // DataSize = -1
	if _, err := parseHotfix(xfthFile(9, 1, e)); err == nil {
		t.Error("expected an error for a negative DataSize")
	}
}

func TestCombineDedupsOnFullRecordIdentity(t *testing.T) {
	rec := func(push int32, data []byte) []byte { return xfthEntry(push, 0x1, 5, 1, data) }

	base, err := parseHotfix(xfthFile(9, 1, rec(1, []byte{1})))
	if err != nil {
		t.Fatal(err)
	}
	// Identical record: held once, at the later file's position.
	same, _ := parseHotfix(xfthFile(9, 1, rec(1, []byte{1})))
	base.Combine(same)
	if len(base.records) != 1 {
		t.Fatalf("identical record was not deduped: %d records", len(base.records))
	}
	// Same 5-tuple but different payload bytes: kept, because identity includes
	// the data.
	other, _ := parseHotfix(xfthFile(9, 1, rec(1, []byte{2})))
	base.Combine(other)
	if len(base.records) != 2 {
		t.Fatalf("record differing only in payload was dropped: %d records", len(base.records))
	}
	// A different build is ignored entirely.
	otherBuild, _ := parseHotfix(xfthFile(9, 2, rec(9, []byte{3})))
	base.Combine(otherBuild)
	if len(base.records) != 2 {
		t.Fatalf("record from another build was merged in: %d records", len(base.records))
	}
}

func TestCombineKeepsEachRegionsRecords(t *testing.T) {
	const synthetic = 0x01000005
	first, err := parseHotfix(xfthFile(9, 70630,
		xfthRegionEntry(91, 114977, 0x1, 1, 3, nil),
		xfthRegionEntry(93, 114977, 0x1, 1, 3, nil),
		xfthRegionEntry(91, synthetic, 0x1, 1, 1, []byte{1}),
		xfthRegionEntry(93, synthetic, 0x1, 1, 1, []byte{1}),
	))
	if err != nil {
		t.Fatal(err)
	}
	last, err := parseHotfix(xfthFile(9, 70630, xfthRegionEntry(93, 114977, 0x1, 1, 3, nil)))
	if err != nil {
		t.Fatal(err)
	}
	first.Combine(last)
	decoded := &Decoded{}
	if _, _, err := first.ApplyHotfixes(&Table{TableHash: 0x1}, dbd.DBDefinition{}, dbd.VersionDefinitions{}, 70630, decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Rows) != 1 {
		t.Errorf("rows %v, want row 1: a later file's region 93 record leaves region 91's push and its later synthetic add in place", decoded.Rows)
	}
}

func TestHighestPushCountsOnlyServerPushes(t *testing.T) {
	h, err := parseHotfix(xfthFile(9, 1,
		xfthEntry(-1, 0x1, 1, 1, []byte{1}),
		xfthEntry(112405, 0x1, 2, 1, []byte{1}),
		xfthEntry(112426, 0x1, 3, 1, []byte{1}),
		xfthEntry(0x01000005, 0x1, 4, 1, []byte{1}),
	))
	if err != nil {
		t.Fatal(err)
	}
	if got := h.HighestPush(); got != 112426 {
		t.Errorf("HighestPush = %d, want 112426", got)
	}

	onDemand, err := parseHotfix(xfthFile(9, 1, xfthEntry(-1, 0x1, 1, 1, []byte{1}), xfthEntry(0x01000005, 0x1, 2, 1, []byte{1})))
	if err != nil {
		t.Fatal(err)
	}
	if got := onDemand.HighestPush(); got != 0 {
		t.Errorf("HighestPush of on-demand rows alone = %d, want 0", got)
	}
}

func TestOrderHotfixReaders(t *testing.T) {
	const own = 70630
	readers := map[uint32]*HotfixReader{}
	for _, build := range []int32{70532, own, 70450, 70700} {
		r, err := parseHotfix(xfthFile(9, build, xfthEntry(1, 0x1, 1, 1, []byte{1})))
		if err != nil {
			t.Fatal(err)
		}
		readers[uint32(build)] = r
	}
	builds := func(ordered []*HotfixReader) []int32 {
		out := make([]int32, len(ordered))
		for i, r := range ordered {
			out[i] = r.BuildID
		}
		return out
	}

	carried, ownReader, newer := OrderHotfixReaders(readers, own, true)
	if got, want := builds(carried), []int32{70450, 70532}; !slices.Equal(got, want) {
		t.Errorf("carried builds = %v, want %v (older builds ascending)", got, want)
	}
	if ownReader != readers[own] {
		t.Errorf("own reader = %v, want build %d's", ownReader, own)
	}
	if want := []uint32{70700}; !slices.Equal(newer, want) {
		t.Errorf("newer builds = %v, want %v", newer, want)
	}
	carried, ownReader, newer = OrderHotfixReaders(readers, own, false)
	if len(carried) != 0 || len(newer) != 0 {
		t.Errorf("without carry, carried %v and newer %v, want none", builds(carried), newer)
	}
	if ownReader != readers[own] {
		t.Errorf("own reader without carry = %v, want build %d's", ownReader, own)
	}

	delete(readers, own)
	carried, ownReader, _ = OrderHotfixReaders(readers, own, true)
	if ownReader != nil {
		t.Errorf("with no cache for the build, own reader = build %d's, want nil", ownReader.BuildID)
	}
	if got, want := builds(carried), []int32{70450, 70532}; !slices.Equal(got, want) {
		t.Errorf("carried builds with no own cache = %v, want %v", got, want)
	}
}

func TestHotfixLayoutMatches(t *testing.T) {
	builds := func(ns ...uint32) []dbd.Build {
		out := make([]dbd.Build, len(ns))
		for i, n := range ns {
			out[i] = dbd.Build{Expansion: 1, Major: 60, Minor: 1, Build: n}
		}
		return out
	}
	def := dbd.DBDefinition{VersionDefinitions: []dbd.VersionDefinitions{
		{Builds: builds(70100)},
		{Builds: builds(70532, 70630)},
	}}
	version, err := dbd.SelectVersion(def, 70630)
	if err != nil {
		t.Fatal(err)
	}
	if !hotfixLayoutMatches(version, 70532) {
		t.Error("a build in the same version block must carry")
	}
	if hotfixLayoutMatches(version, 70100) {
		t.Error("a build in another version block must not carry")
	}
	if hotfixLayoutMatches(version, 69000) {
		t.Error("a build the definition does not list must not carry")
	}
}

func TestApplyHotfixesCarryGuard(t *testing.T) {
	r, err := parseHotfix(xfthFile(9, 70100, xfthEntry(1, 0x1, 1, 1, []byte{1})))
	if err != nil {
		t.Fatal(err)
	}
	version := dbd.VersionDefinitions{Builds: []dbd.Build{{Expansion: 1, Major: 60, Minor: 1, Build: 70630}}}
	for _, c := range []struct {
		hash        uint32
		wantSkipped bool
	}{{0x1, true}, {0x2, false}} {
		applied, skipped, err := r.ApplyHotfixes(&Table{TableHash: c.hash}, dbd.DBDefinition{}, version, 70630, &Decoded{})
		if err != nil {
			t.Fatal(err)
		}
		if applied || skipped != c.wantSkipped {
			t.Errorf("table %#x: applied %v, skipped %v, want false, %v", c.hash, applied, skipped, c.wantSkipped)
		}
	}
}

func TestApplyHotfixesLaterOfServerAndSyntheticRecordWins(t *testing.T) {
	const synthetic = 0x01000005
	r, err := parseHotfix(xfthFile(9, 70630,
		xfthEntry(synthetic, 0x1, 1, 1, []byte{1}),
		xfthEntry(114977, 0x1, 1, 0, nil),
		xfthEntry(114977, 0x1, 2, 0, nil),
		xfthEntry(synthetic, 0x1, 2, 1, []byte{1}),
	))
	if err != nil {
		t.Fatal(err)
	}
	decoded := &Decoded{}
	if _, _, err := r.ApplyHotfixes(&Table{TableHash: 0x1}, dbd.DBDefinition{}, dbd.VersionDefinitions{}, 70630, decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Rows) != 1 || decoded.Rows[0].ID != 2 {
		t.Errorf("rows %v, want row 2 alone: row 1's server push delete follows its synthetic add, row 2's synthetic add follows its delete", decoded.Rows)
	}
}

// Each region settles a row on its own. The highest server push decides, on the same push a valid record, among valid ones the later.
func TestApplyHotfixesRegionsSettleARowApart(t *testing.T) {
	const synthetic = 0x01000005
	rec := func(region, push, row int32, value byte) []byte {
		if value == 0 {
			return xfthRegionEntry(region, push, 0x1, row, 3, nil)
		}
		return xfthRegionEntry(region, push, 0x1, row, 1, []byte{value})
	}
	r, err := parseHotfix(xfthFile(9, 70630,
		rec(91, 114977, 1, 1),
		rec(91, 114977, 2, 0),
		rec(91, synthetic, 2, 2),
		rec(91, 114977, 3, 0),
		rec(91, 114000, 4, 4),
		rec(91, 114977, 4, 0),
		rec(91, synthetic, 5, 5),
		rec(91, 114977, 5, 0),
		rec(91, synthetic, 6, 6),
		rec(91, 114977, 7, 7),
		rec(93, 114977, 1, 0),
		rec(93, 114977, 2, 0),
		rec(93, 114977, 3, 0),
		rec(93, 114000, 4, 4),
		rec(93, 114977, 5, 0),
		rec(93, 114977, 6, 0),
		rec(93, 114977, 7, 8),
	))
	if err != nil {
		t.Fatal(err)
	}
	def := dbd.DBDefinition{ColumnDefinitions: map[string]dbd.ColumnDefinition{"V": {Type: "int"}}}
	version := dbd.VersionDefinitions{Definitions: []dbd.Definition{{Name: "V", Size: 8}}}
	decoded := &Decoded{Rows: []Row{{ID: 3, Values: []any{int64(3)}}}}
	if _, _, err := r.ApplyHotfixes(&Table{TableHash: 0x1}, def, version, 70630, decoded); err != nil {
		t.Fatal(err)
	}
	got := map[int32]any{}
	for _, row := range decoded.Rows {
		got[row.ID] = row.Values[0]
	}
	if want := map[int32]any{1: int64(1), 2: int64(2), 7: int64(8)}; !maps.Equal(got, want) {
		t.Errorf("rows %v, want %v: the region with the highest server push decides a row, on the same push a valid record, among valid records the later one", got, want)
	}
}

func TestApplyHotfixesLaterFileDecidesOrder(t *testing.T) {
	const synthetic = 0x01000005
	first, err := parseHotfix(xfthFile(9, 70630, xfthEntry(2, 0x1, 1, 0, nil)))
	if err != nil {
		t.Fatal(err)
	}
	last, err := parseHotfix(xfthFile(9, 70630,
		xfthEntry(1, 0x1, 1, 1, []byte{1}),
		xfthEntry(synthetic, 0x1, 1, 1, []byte{1}),
		xfthEntry(2, 0x1, 1, 0, nil),
	))
	if err != nil {
		t.Fatal(err)
	}
	first.Combine(last)
	decoded := &Decoded{}
	if _, _, err := first.ApplyHotfixes(&Table{TableHash: 0x1}, dbd.DBDefinition{}, dbd.VersionDefinitions{}, 70630, decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Rows) != 0 {
		t.Errorf("rows %v, want none: in the later file the server push delete follows the synthetic add", decoded.Rows)
	}
}

// WalkDir does not descend into a symlinked root, so without resolving it
// first the scan finds nothing.
func TestLoadHotfixCachesFollowsSymlinkedRoots(t *testing.T) {
	dir := t.TempDir()
	install := filepath.Join(dir, "install")
	cacheDir := filepath.Join(install, "_classic_beta_", "Cache", "ADB", "enUS")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := xfthFile(9, 69913, xfthEntry(1, 0x919BE54E, 276631, 1, []byte{1, 2, 3}))
	if err := os.WriteFile(filepath.Join(cacheDir, "DBCache.bin"), file, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(install, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	for _, root := range []string{install, link} {
		readers, err := LoadHotfixCaches(filepath.Join(dir, "no-caches-dir"), root)
		if err != nil {
			t.Fatalf("LoadHotfixCaches(%s): %v", root, err)
		}
		r := readers[69913]
		if r == nil || len(r.records) != 1 {
			t.Errorf("LoadHotfixCaches(%s): want 1 record for build 69913, got %+v", root, readers)
		}
	}
}
