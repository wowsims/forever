package database

// Runs the craft skill query on a fixture shaped like the game files, holding only the columns it reads, so it needs
// no game files database.

import (
	"database/sql"
	"path/filepath"
	"testing"
)

const craftSkillSchema = `
CREATE TABLE SkillLine (ID INTEGER PRIMARY KEY, DisplayName_lang TEXT);
CREATE TABLE SkillLineAbility (ID INTEGER PRIMARY KEY, Spell INTEGER, SkillLine INTEGER, MinSkillLineRank INTEGER);
CREATE TABLE ItemEffect (ID INTEGER PRIMARY KEY, SpellID INTEGER, TriggerType INTEGER);
CREATE TABLE ItemXItemEffect (ID INTEGER PRIMARY KEY, ItemID INTEGER, ItemEffectID INTEGER);
CREATE TABLE ItemSparse (ID INTEGER PRIMARY KEY, Display_lang TEXT, RequiredSkill INTEGER, RequiredSkillRank INTEGER);
`

// Shining Silver Breastplate (2675) states its rank on its Blacksmithing row and has no recipe item. Annihilator
// (16991) states 1 there, and Plans: Annihilator (12835) the rank. Wildthorn Mail (16650) is on the Leatherworking
// line, and a Blacksmithing item teaching it counts for nothing. Light Armor Kit (2152) states 1 and has no recipe
// item. Spotted Yellowtail (18238) is a Cooking recipe, which Recipe: Spotted Yellowtail (13939) teaches at 225. Frost
// Armor (168) is a mage spell, taught on the Frost line, whose rank no recipe item gives.
const craftSkillFixture = `
INSERT INTO SkillLine (ID, DisplayName_lang) VALUES (164, 'Blacksmithing'), (165, 'Leatherworking'), (185, 'Cooking'), (6, 'Frost');
INSERT INTO SkillLineAbility (Spell, SkillLine, MinSkillLineRank) VALUES
	(2675, 164, 135), (16991, 164, 1), (16650, 165, 1), (2152, 165, 1), (18238, 185, 1), (168, 6, 10);
INSERT INTO ItemEffect (ID, SpellID, TriggerType) VALUES (1, 16991, 6), (2, 16650, 6), (3, 16650, 6), (4, 18238, 6);
INSERT INTO ItemXItemEffect (ItemID, ItemEffectID) VALUES (12835, 1), (12691, 2), (99999, 3), (13939, 4);
INSERT INTO ItemSparse (ID, Display_lang, RequiredSkill, RequiredSkillRank) VALUES
	(12835, 'Plans: Annihilator', 164, 300), (12691, 'Pattern: Wildthorn Mail', 165, 245), (99999, 'Plans: Wildthorn Mail', 164, 100),
	(13939, 'Recipe: Spotted Yellowtail', 185, 225);
`

func TestCraftSkillsTakeTheRecipesRank(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "game_files.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if _, err := sqlDB.Exec(craftSkillSchema + craftSkillFixture); err != nil {
		t.Fatalf("building the fixture: %v", err)
	}
	skills, err := craftSkills(&DBHelper{db: sqlDB})
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name  string
		spell int32
		want  *itemRequirement
	}{
		{"a craft with no recipe item takes its skill line's rank", 2675, &itemRequirement{Name: "Blacksmithing", Rank: 135}},
		{"a recipe item's rank wins over the skill line's", 16991, &itemRequirement{Name: "Blacksmithing", Rank: 300}},
		{"only a recipe item of the craft's own profession gives the rank", 16650, &itemRequirement{Name: "Leatherworking", Rank: 245}},
		{"a skill line's rank of 1 counts as none", 2152, nil},
		{"a Cooking recipe takes its rank as a profession's does", 18238, &itemRequirement{Name: "Cooking", Rank: 225}},
		{"a spell on no profession's line takes none", 168, nil},
	} {
		got := skills[c.spell]
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: skill = %+v, want %+v", c.name, got, c.want)
		}
	}
}
