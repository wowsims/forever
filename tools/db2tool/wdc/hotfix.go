// Go translation of DBCD.IO's hotfix support (https://github.com/wowdev/DBCD,
// v2.1.2, commit 2180edb4d08b3822b3cfa964293ba8ccd4236ac0), plus the DBCache
// scanning and SStrHash table-name hash from wow.tools.local
// (https://github.com/Marlamin/wow.tools.local).
// Copyright (c) 2020 wowdev; Copyright (c) 2022 Martin Benjamins.
// MIT License — see tools/db2tool/NOTICES.md.

package wdc

import (
	"encoding/binary"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/wowsims/forever/tools/db2tool/dbd"
)

const hotfixMagic = "XFTH"

// HotfixEntry is one XFTH v9 record: the HotfixEntryV9 header plus its data
// blob. DataSize always equals len(Data) after parsing. It is kept explicit
// because it is part of the Combine dedup identity.
type HotfixEntry struct {
	RegionID  int32
	PushID    int32
	UniqueID  int32
	TableHash uint32
	RecordID  int32
	DataSize  int32
	IsValid   bool // status/op byte == 1
	Data      []byte
}

// hotfixIdentity is the identity Combine dedups on: the region, the 5-tuple
// and the record's data bytes, so records that differ only in data are both
// kept. UniqueID never participates.
type hotfixIdentity struct {
	regionID  int32
	pushID    int32
	tableHash uint32
	recordID  int32
	isValid   bool
	dataSize  int32
	data      string
}

func (e *HotfixEntry) identity() hotfixIdentity {
	return hotfixIdentity{
		regionID:  e.RegionID,
		pushID:    e.PushID,
		tableHash: e.TableHash,
		recordID:  e.RecordID,
		isValid:   e.IsValid,
		dataSize:  e.DataSize,
		data:      string(e.Data),
	}
}

// HotfixReader holds every hotfix record of one DBCache build, in
// file/combine insertion order.
type HotfixReader struct {
	Version int32
	BuildID int32
	records []HotfixEntry
}

// ReadHotfixFile parses one DBCache-format file. Only XFTH version 9 is
// supported. Older versions fail loud.
func ReadHotfixFile(path string) (*HotfixReader, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	h, err := parseHotfix(buf)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return h, nil
}

func parseHotfix(buf []byte) (*HotfixReader, error) {
	if len(buf) < 12 {
		return nil, fmt.Errorf("hotfix file is corrupted (shorter than the 12-byte header)")
	}
	if string(buf[0:4]) != hotfixMagic {
		return nil, fmt.Errorf("hotfix file is corrupted (bad magic %q)", string(buf[0:4]))
	}
	h := &HotfixReader{
		Version: int32(binary.LittleEndian.Uint32(buf[4:8])),
		BuildID: int32(binary.LittleEndian.Uint32(buf[8:12])),
	}
	if h.Version != 9 {
		return nil, fmt.Errorf("unsupported DBCache version %d (only XFTH v9 is supported)", h.Version)
	}
	// Version >= 5 extended header: a 32-byte SHA hash, skipped.
	if len(buf) < 44 {
		return nil, fmt.Errorf("hotfix file is corrupted (shorter than the 44-byte extended header)")
	}
	pos := 44

	for pos < len(buf) {
		if pos+4 > len(buf) || string(buf[pos:pos+4]) != hotfixMagic {
			return nil, fmt.Errorf("hotfix file is corrupted (bad entry magic at offset %d)", pos)
		}
		pos += 4
		if pos+28 > len(buf) {
			return nil, fmt.Errorf("hotfix file is corrupted (truncated entry header at offset %d)", pos)
		}
		e := HotfixEntry{
			RegionID:  int32(binary.LittleEndian.Uint32(buf[pos:])),
			PushID:    int32(binary.LittleEndian.Uint32(buf[pos+4:])),
			UniqueID:  int32(binary.LittleEndian.Uint32(buf[pos+8:])),
			TableHash: binary.LittleEndian.Uint32(buf[pos+12:]),
			RecordID:  int32(binary.LittleEndian.Uint32(buf[pos+16:])),
			DataSize:  int32(binary.LittleEndian.Uint32(buf[pos+20:])),
			IsValid:   buf[pos+24] == 1,
			// buf[pos+25:pos+28] is padding.
		}
		pos += 28
		if e.DataSize < 0 || pos+int(e.DataSize) > len(buf) {
			return nil, fmt.Errorf("hotfix file is corrupted (truncated entry data at offset %d, size %d)", pos, e.DataSize)
		}
		e.Data = buf[pos : pos+int(e.DataSize) : pos+int(e.DataSize)]
		pos += int(e.DataSize)
		h.records = append(h.records, e)
	}
	return h, nil
}

// Combine merges another reader into this one: other's records are appended
// in order, and a record identical to one already held moves to other's
// position, so the later file's order decides. Readers for a different build
// are ignored.
func (h *HotfixReader) Combine(other *HotfixReader) {
	if other.BuildID != h.BuildID {
		return
	}
	incoming := make(map[hotfixIdentity]struct{}, len(other.records))
	for i := range other.records {
		incoming[other.records[i].identity()] = struct{}{}
	}
	h.records = slices.DeleteFunc(h.records, func(e HotfixEntry) bool {
		_, ok := incoming[e.identity()]
		return ok
	})
	h.records = append(h.records, other.records...)
}

// The highest server push among the records, the hotfix level the reader brings, or 0 if it holds
// none. Push -1 marks a row the game cached on demand, and ids from 0x01000000 up are synthetic ones
// given to on-demand rows, so neither counts.
func (h *HotfixReader) HighestPush() int32 {
	var highest int32
	for i := range h.records {
		if push := h.records[i].PushID; isServerPush(push) {
			highest = max(highest, push)
		}
	}
	return highest
}

func isServerPush(push int32) bool {
	return push > 0 && !isSyntheticPush(push)
}

func isSyntheticPush(push int32) bool {
	return push >= 0x01000000
}

// The readers that overlay build: own is build's own reader, or nil. With carry, carried holds the
// readers of older builds in ascending build order, applied before own so a same-build record wins,
// and newer lists the builds after build, whose caches are never carried.
func OrderHotfixReaders(readers map[uint32]*HotfixReader, build uint32, carry bool) (carried []*HotfixReader, own *HotfixReader, newer []uint32) {
	for _, b := range slices.Sorted(maps.Keys(readers)) {
		switch {
		case b == build:
			own = readers[b]
		case carry && b < build:
			carried = append(carried, readers[b])
		case carry:
			newer = append(newer, b)
		}
	}
	return carried, own, newer
}

// Whether version, the .dbd block of the extracted build, also lists hotfixBuild. The .dbd lists each build in one
// block only.
func hotfixLayoutMatches(version dbd.VersionDefinitions, hotfixBuild uint32) bool {
	return slices.ContainsFunc(version.Builds, func(b dbd.Build) bool { return b.Build == hotfixBuild })
}

// CombineHotfixFiles parses each file in order into readers keyed by BuildId:
// the first file seen for a build becomes its base reader and later files
// Combine into it.
func CombineHotfixFiles(files []string) (map[uint32]*HotfixReader, error) {
	readers := make(map[uint32]*HotfixReader)
	for _, f := range files {
		r, err := ReadHotfixFile(f)
		if err != nil {
			return nil, err
		}
		if base, ok := readers[uint32(r.BuildID)]; ok {
			base.Combine(r)
		} else {
			readers[uint32(r.BuildID)] = r
		}
		fmt.Printf("Loaded hotfixes from %s for build %d\n", f, r.BuildID)
	}
	return readers, nil
}

// LoadHotfixCaches scans for cache files: if cachesDir exists, every *.bin
// under it (recursively) loads first, then every file named DBCache.bin
// anywhere under baseDir (skipped when baseDir is empty, as in CDN mode).
// Finding no cache file is not an error. A malformed or unsupported-version
// file fails loud. Files are visited in WalkDir's deterministic lexical
// order.
//
// Both roots are resolved through any symlinks before the walk. WalkDir never
// follows symlinks, and that includes a root that is itself one. An install
// reached through a linked path would otherwise scan clean and silently run
// hotfix-free.
func LoadHotfixCaches(cachesDir, baseDir string) (map[uint32]*HotfixReader, error) {
	var files []string
	if st, err := os.Stat(cachesDir); err == nil && st.IsDir() {
		root, err := filepath.EvalSymlinks(cachesDir)
		if err != nil {
			return nil, err
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".bin") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if baseDir == "" { // CDN mode: no install to scan
		return CombineHotfixFiles(files)
	}
	root, err := filepath.EvalSymlinks(baseDir)
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == "DBCache.bin" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return CombineHotfixFiles(files)
}

// SStrHash is the Blizzard SStrHash variant DBCache table hashes use.
// Callers hash the UPPERCASED table name. The result equals the table's WDC5
// header TableHash.
func SStrHash(s string) uint32 {
	sHashtable := [16]uint32{
		0x486E26EE, 0xDCAA16B3, 0xE1918EEF, 0x202DAFDB,
		0x341C7DC7, 0x1C365303, 0x40EF2D37, 0x65FD5E49,
		0xD6057177, 0x904ECE93, 0x1C38024F, 0x98FD323B,
		0xE3061AE7, 0xA39B0FA1, 0x9797F25F, 0xE4444563,
	}
	v := uint32(0x7fed7fed)
	x := uint32(0xeeeeeeee)
	for i := 0; i < len(s); i++ {
		c := uint32(s[i])
		v += x
		v ^= sHashtable[(c>>4)&0xf] - sHashtable[c&0xf]
		x = x*33 + v + c + 3
	}
	return v
}

// ApplyHotfixes overlays this reader's records for table t onto decoded in
// place. A cache holds a push once for each region it covers, and each
// region's records settle a row on their own, in a stable ascending-PushId
// sort (file/combine insertion order preserved within a PushId), except that
// a record cached on demand under a synthetic push id is dropped when a server
// push record of the same row and region comes after it in insertion order:
// the later of the two holds the newer row, and a synthetic id says nothing
// about when the row was fetched. Within one build, a later --dbcache file
// counts as later. The region with the highest server push for a row decides
// the row. If regions hold the same push, an Add outranks a delete: one
// region's copy of a push can hold a row as not valid while another's holds it
// valid. Among Adds the one later in that sort decides. An Add
// (IsValid && DataSize > 0) replaces or inserts the whole row decoded from
// the blob. Otherwise, if shouldDelete, the row is deleted. Rows come back
// out in ascending-ID order, the order the sqlite inserts expect. If version
// does not list the reader's build, a reader of another build applies nothing
// and reports layoutSkipped if it holds records for t. The applied result
// reports whether any record applied.
func (h *HotfixReader) ApplyHotfixes(t *Table, def dbd.DBDefinition, version dbd.VersionDefinitions, buildNumber uint32, decoded *Decoded) (applied, layoutSkipped bool, err error) {
	type regionRow struct{ region, record int32 }
	var recs []*HotfixEntry
	lastPush := make(map[regionRow]int) // Each region's last server push record of a row, by insertion index.
	for i := range h.records {
		if r := &h.records[i]; r.TableHash == t.TableHash && isServerPush(r.PushID) {
			lastPush[regionRow{r.RegionID, r.RecordID}] = i
		}
	}
	for i := range h.records {
		r := &h.records[i]
		if r.TableHash != t.TableHash {
			continue
		}
		if isSyntheticPush(r.PushID) && i < lastPush[regionRow{r.RegionID, r.RecordID}] {
			continue
		}
		recs = append(recs, r)
	}
	if len(recs) == 0 {
		return false, false, nil
	}
	if hotfixBuild := uint32(h.BuildID); hotfixBuild != buildNumber && !hotfixLayoutMatches(version, hotfixBuild) {
		return false, true, nil
	}

	plans, err := buildFieldPlans(def, version, buildNumber)
	if err != nil {
		return false, false, err
	}

	sort.SliceStable(recs, func(i, j int) bool { return recs[i].PushID < recs[j].PushID })

	// The shouldDelete carve-out only affects TactKey (0xDF2F53CF) and
	// BroadcastText (0x021826BB), neither of which is in Tables[].
	anyValidCached := false
	for _, r := range recs {
		if r.IsValid && r.PushID == -1 && r.DataSize > 0 {
			anyValidCached = true
			break
		}
	}
	shouldDelete := (t.TableHash != 0xDF2F53CF && t.TableHash != 0x021826BB) || !anyValidCached

	byID := make(map[int32][]any, len(decoded.Rows))
	for _, row := range decoded.Rows {
		byID[row.ID] = row.Values
	}

	type verdict struct {
		at   int   // The record the region ends on, by index in recs.
		push int32 // The region's highest server push for the row.
	}
	isAdd := func(rec *HotfixEntry) bool { return rec.IsValid && rec.DataSize > 0 }
	regions := make(map[regionRow]verdict)
	for i, rec := range recs {
		if !isAdd(rec) && !shouldDelete {
			continue // RowOp.Ignore
		}
		key := regionRow{rec.RegionID, rec.RecordID}
		v := verdict{at: i, push: regions[key].push}
		if isServerPush(rec.PushID) {
			v.push = max(v.push, rec.PushID)
		}
		regions[key] = v
	}
	outranks := func(v, w verdict) bool {
		if v.push != w.push {
			return v.push > w.push
		}
		if a, b := isAdd(recs[v.at]), isAdd(recs[w.at]); a != b {
			return a
		}
		return v.at > w.at
	}
	decided := make(map[int32]verdict)
	for key, v := range regions {
		if w, ok := decided[key.record]; !ok || outranks(v, w) {
			decided[key.record] = v
		}
	}
	for _, id := range slices.Sorted(maps.Keys(decided)) {
		rec := recs[decided[id].at]
		if !isAdd(rec) { // RowOp.Delete
			delete(byID, id)
			continue
		}
		values, err := decodeHotfixRow(t, plans, rec)
		if err != nil {
			return false, false, fmt.Errorf("hotfix record %d (push %d): %w", rec.RecordID, rec.PushID, err)
		}
		byID[id] = values
	}

	ids := make([]int32, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	rows := make([]Row, len(ids))
	for i, id := range ids {
		rows[i] = Row{ID: id, Values: byID[id]}
	}
	decoded.Rows = rows
	return true, false, nil
}

// decodeHotfixRow decodes one hotfix data blob. Hotfix blobs are NOT
// bitpacked: fields are byte-aligned little-endian values in definition
// order, at their DBD-declared widths, with strings inline null-terminated.
// The non-inline ID is absent from the blob and comes from RecordId. A
// non-inline relation IS in the blob at its DBD-declared type, then
// converted to int.
func decodeHotfixRow(t *Table, plans []fieldPlan, rec *HotfixEntry) ([]any, error) {
	r := newBitReader(padRecordData(rec.Data))
	values := make([]any, len(plans))

	for i := range plans {
		p := &plans[i]

		// The record ID replaces the field for a non-inline DBD id, and for
		// the id field if the table's Index flag is set.
		if p.isNonInlineID || (t.Flags&flagIndex != 0 && i == int(t.IdFieldIndex)) {
			values[i] = int64(rec.RecordID)
			continue
		}

		if p.isNonInlineRel {
			if p.arrLength != 0 {
				return nil, fmt.Errorf("field %s: non-inline relation arrays are not supported", p.name)
			}
			if p.hfKind != kindInt {
				return nil, fmt.Errorf("field %s: non-integer non-inline relation is not supported", p.name)
			}
			v, err := toInt32Checked(rawToInt(r.ReadValue64(p.hfSize), p.hfSize, p.hfSigned))
			if err != nil {
				return nil, fmt.Errorf("field %s: %w", p.name, err)
			}
			values[i] = v
			continue
		}

		if p.arrLength != 0 {
			switch p.kind {
			case kindString:
				out := make([]string, p.arrLength)
				for j := range out {
					out[j] = r.ReadCString()
				}
				values[i] = out
			case kindFloat:
				out := make([]float32, p.arrLength)
				for j := range out {
					out[j] = math.Float32frombits(uint32(r.ReadValue64(32)))
				}
				values[i] = out
			default:
				if p.size == 64 && !p.signed {
					out := make([]uint64, p.arrLength)
					for j := range out {
						out[j] = r.ReadValue64(64)
					}
					values[i] = out
				} else {
					out := make([]int64, p.arrLength)
					for j := range out {
						out[j] = rawToInt(r.ReadValue64(p.size), p.size, p.signed).(int64)
					}
					values[i] = out
				}
			}
			continue
		}

		switch p.kind {
		case kindString:
			values[i] = r.ReadCString()
		case kindFloat:
			values[i] = math.Float32frombits(uint32(r.ReadValue64(32)))
		default:
			values[i] = rawToInt(r.ReadValue64(p.size), p.size, p.signed)
		}
	}
	// The blob is deliberately not validated to be fully consumed.
	return values, nil
}

// toInt32Checked converts to the int32 range: value-preserving,
// overflow-checked.
func toInt32Checked(v any) (int64, error) {
	switch x := v.(type) {
	case int64:
		if x < math.MinInt32 || x > math.MaxInt32 {
			return 0, fmt.Errorf("relation value %d overflows int32", x)
		}
		return x, nil
	case uint64:
		if x > math.MaxInt32 {
			return 0, fmt.Errorf("relation value %d overflows int32", x)
		}
		return int64(x), nil
	}
	return 0, fmt.Errorf("relation value has unexpected type %T", v)
}
