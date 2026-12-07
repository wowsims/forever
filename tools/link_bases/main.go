// Writes the bases short share links are compressed against (assets/link_bases/README.md): for each spec page, the
// presets under its folder as the bytes a link carries them in, and index.json, which names each page's newest base.
// A base is never rewritten or deleted, since links made against it stay in use. A page whose presets are unchanged
// keeps its base.
//
//	go run --tags=with_db ./tools/link_bases
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	linkbases "github.com/wowsims/forever/assets/link_bases"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
	"google.golang.org/protobuf/encoding/protowire"
	googleProto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func main() {
	specsDir := flag.String("specs", "ui/specs", "the folder of the spec pages")
	outDir := flag.String("out", "assets/link_bases", "the folder of the bases")
	flag.Parse()

	pages, err := filepath.Glob(filepath.Join(*specsDir, "*", "*", "spec.ts"))
	if err != nil || len(pages) == 0 {
		log.Fatalf("no spec pages under %s: %v", *specsDir, err)
	}

	indexPath := filepath.Join(*outDir, "index.json")
	index := map[string]string{}
	if data, err := os.ReadFile(indexPath); err == nil {
		if err := json.Unmarshal(data, &index); err != nil {
			log.Fatalf("%s: %v", indexPath, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		log.Fatal(err)
	}

	for _, specFile := range pages {
		folder := filepath.Dir(specFile)
		page := filepath.Base(filepath.Dir(folder)) + "/" + filepath.Base(folder)
		base := baseOf(folder)
		if len(base) == 0 {
			continue
		}
		id := linkbases.ID(base)
		path := filepath.Join(*outDir, id+".bin")
		if held, err := os.ReadFile(path); err == nil {
			if string(held) != string(base) {
				log.Fatalf("%s: base %s already exists with other bytes; change a preset of the page so its id moves", page, id)
			}
		} else if err := os.WriteFile(path, base, 0o644); err != nil {
			log.Fatal(err)
		}
		if index[page] != id {
			fmt.Printf("%s: %s -> %s (%d bytes)\n", page, orNone(index[page]), id, len(base))
			index[page] = id
		}
	}

	data, err := json.MarshalIndent(index, "", "\t")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(indexPath, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

func orNone(id string) string {
	if id == "" {
		return "none"
	}
	return id
}

// The presets of the spec page at folder, one after the other. A link repeats most of a preset it started from byte
// for byte, and deflate copies whatever a link shares with the base. What comes last is the cheapest to copy and is
// kept when the base is cut to size, so the builds, which hold whole settings, come last and the gear sets first.
func baseOf(folder string) []byte {
	var gear, rotations, settings, builds [][]byte
	defaults := readSIML(filepath.Join(folder, "defaults.siml"))

	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".gear.json"):
			gear = append(gear, marshal(core.EquipmentSpecFromJsonString(read(path))))
		case strings.HasSuffix(name, ".apl.json"):
			rotations = append(rotations, marshal(core.APLRotationFromJsonString(read(path))))
		case strings.HasSuffix(name, ".siml"):
			file := readSIML(path)
			if file == nil {
				return nil
			}
			switch {
			case strings.HasSuffix(name, ".gear.siml"):
				gear = append(gear, marshal(file.Equipment()))
			case strings.HasSuffix(name, ".apl.siml"):
				rotations = append(rotations, marshal(file.Rotation()))
			case defaults != nil && filepath.Base(filepath.Dir(path)) == "builds":
				// A build as the site loads it: over the page's defaults.
				loaded := googleProto.Clone(defaults.Settings).(*proto.IndividualSimSettings)
				siml.LoadBuild(loaded, file.Settings)
				builds = append(builds, marshal(loaded))
			default:
				settings = append(settings, marshal(file.Settings))
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// A build holds its rotation and gear set whole, so a preset a later piece already holds is left out.
	var base []byte
	groups := [][][]byte{gear, rotations, settings, builds}
	for i := len(groups) - 1; i >= 0; i-- {
		var group []byte
		for _, piece := range groups[i] {
			if !bytes.Contains(base, piece) {
				group = append(group, piece...)
			}
		}
		base = append(group, base...)
	}
	if len(base) > linkbases.MaxBaseSize {
		base = base[len(base)-linkbases.MaxBaseSize:]
	}
	return base
}

func read(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return string(data)
}

// The file at path, or nil when there is none. The names a SIML file writes read only with the with_db build tag.
func readSIML(path string) *siml.File {
	file, err := siml.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return file
}

// m as the site writes it: fields in the order the .proto declares them, where Go writes them by number. A link then
// repeats a preset byte for byte. Map entries go in key order, so the same presets give the same base on every run.
func marshal(m googleProto.Message) []byte {
	return appendMessage(nil, m.ProtoReflect())
}

func appendMessage(b []byte, m protoreflect.Message) []byte {
	fields := m.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if !m.Has(fd) {
			continue
		}
		v := m.Get(fd)
		switch {
		case fd.IsMap():
			keys := []protoreflect.MapKey{}
			v.Map().Range(func(k protoreflect.MapKey, _ protoreflect.Value) bool { keys = append(keys, k); return true })
			sort.Slice(keys, func(a, c int) bool { return keys[a].String() < keys[c].String() })
			for _, k := range keys {
				var entry []byte
				entry = appendField(entry, fd.MapKey(), k.Value())
				entry = appendField(entry, fd.MapValue(), v.Map().Get(k))
				b = protowire.AppendTag(b, fd.Number(), protowire.BytesType)
				b = protowire.AppendBytes(b, entry)
			}
		case fd.IsList() && fd.IsPacked():
			var packed []byte
			for j := 0; j < v.List().Len(); j++ {
				packed = appendValue(packed, fd, v.List().Get(j))
			}
			b = protowire.AppendTag(b, fd.Number(), protowire.BytesType)
			b = protowire.AppendBytes(b, packed)
		case fd.IsList():
			for j := 0; j < v.List().Len(); j++ {
				b = appendField(b, fd, v.List().Get(j))
			}
		default:
			b = appendField(b, fd, v)
		}
	}
	return append(b, m.GetUnknown()...)
}

func wireType(fd protoreflect.FieldDescriptor) protowire.Type {
	switch fd.Kind() {
	case protoreflect.DoubleKind, protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind:
		return protowire.Fixed64Type
	case protoreflect.FloatKind, protoreflect.Fixed32Kind, protoreflect.Sfixed32Kind:
		return protowire.Fixed32Type
	case protoreflect.StringKind, protoreflect.BytesKind, protoreflect.MessageKind:
		return protowire.BytesType
	}
	return protowire.VarintType
}

func appendField(b []byte, fd protoreflect.FieldDescriptor, v protoreflect.Value) []byte {
	return appendValue(protowire.AppendTag(b, fd.Number(), wireType(fd)), fd, v)
}

func appendValue(b []byte, fd protoreflect.FieldDescriptor, v protoreflect.Value) []byte {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return protowire.AppendVarint(b, protowire.EncodeBool(v.Bool()))
	case protoreflect.EnumKind:
		return protowire.AppendVarint(b, uint64(v.Enum()))
	case protoreflect.Int32Kind, protoreflect.Int64Kind:
		return protowire.AppendVarint(b, uint64(v.Int()))
	case protoreflect.Uint32Kind, protoreflect.Uint64Kind:
		return protowire.AppendVarint(b, v.Uint())
	case protoreflect.Sint32Kind, protoreflect.Sint64Kind:
		return protowire.AppendVarint(b, protowire.EncodeZigZag(v.Int()))
	case protoreflect.DoubleKind:
		return protowire.AppendFixed64(b, math.Float64bits(v.Float()))
	case protoreflect.FloatKind:
		return protowire.AppendFixed32(b, math.Float32bits(float32(v.Float())))
	case protoreflect.Fixed64Kind:
		return protowire.AppendFixed64(b, v.Uint())
	case protoreflect.Sfixed64Kind:
		return protowire.AppendFixed64(b, uint64(v.Int()))
	case protoreflect.Fixed32Kind:
		return protowire.AppendFixed32(b, uint32(v.Uint()))
	case protoreflect.Sfixed32Kind:
		return protowire.AppendFixed32(b, uint32(v.Int()))
	case protoreflect.StringKind:
		return protowire.AppendString(b, v.String())
	case protoreflect.BytesKind:
		return protowire.AppendBytes(b, v.Bytes())
	case protoreflect.MessageKind:
		return protowire.AppendBytes(b, appendMessage(nil, v.Message()))
	}
	panic(fd.Kind())
}
