package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/wowsims/forever/tools"
	"github.com/wowsims/forever/tools/database/overrides"
)

const (
	AllTheThingsFile   = "allthethings_db.json"
	QuestieFile        = "questie_db.json"
	QuestieQuestsFile  = "questie_quests.json"
	sourceVersionsFile = "source_versions.json"
)

// The version of each outside item source the committed files under assets/db_inputs come from.
type sourceVersions struct {
	Questie      string `json:"questie"`      // A QuestieDB release, without its "v".
	AllTheThings string `json:"allTheThings"` // A commit.
}

// Rewrites the item sources QuestieDB and AllTheThings give, from their pinned versions, or with latest from their
// newest, which it pins. It tries each on its own: one that fails keeps its committed files and its pin, and is in the
// error with any other that failed. AtlasLoot's file is kept by hand and stays as it is.
func UpdateSources(inputsDir string, placement *NpcPlacement, latest bool) error {
	versionsPath := filepath.Join(inputsDir, sourceVersionsFile)
	var pinned sourceVersions
	data, err := os.ReadFile(versionsPath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &pinned); err != nil {
		return fmt.Errorf("%s: %w", versionsPath, err)
	}
	versions := pinned

	reader, questieErr := updateQuestie(inputsDir, placement, &versions.Questie, latest)
	if questieErr != nil && latest {
		// AllTheThings takes its names and zones from the release the committed files hold.
		reader, _ = readQuestieRelease(pinned.Questie, placement)
	}
	attErr := errors.New("needs QuestieDB's names")
	var questsErr error
	if reader != nil {
		attErr = updateAllTheThings(inputsDir, placement, reader, &versions.AllTheThings, latest)
		questsErr = addAllTheThingsQuests(inputsDir, reader)
	}

	report := func(name, from, to string, err error) error {
		switch {
		case err != nil:
			fmt.Printf("sources: %s kept at %s, FAILED: %v\n", name, from, err)
			return fmt.Errorf("%s: %w", name, err)
		case from != to:
			fmt.Printf("sources: %s updated from %s to %s\n", name, from, to)
		default:
			fmt.Printf("sources: %s is up to date at %s\n", name, from)
		}
		return nil
	}
	failed := errors.Join(
		report("QuestieDB", pinned.Questie, versions.Questie, questieErr),
		report("AllTheThings", pinned.AllTheThings, versions.AllTheThings, attErr),
	)
	if questsErr != nil {
		fmt.Printf("sources: AllTheThings' quests FAILED: %v\n", questsErr)
		failed = errors.Join(failed, fmt.Errorf("AllTheThings' quests: %w", questsErr))
	}
	fmt.Println("sources: AtlasLoot is kept by hand and was not checked")
	if versions == pinned {
		return failed
	}
	data, err = json.MarshalIndent(versions, "", "\t")
	if err != nil {
		return errors.Join(failed, err)
	}
	return errors.Join(failed, os.WriteFile(versionsPath, append(data, '\n'), 0666))
}

func updateQuestie(inputsDir string, placement *NpcPlacement, version *string, latest bool) (*questieReader, error) {
	release := *version
	if latest {
		var err error
		if release, err = latestQuestieRelease(); err != nil {
			return nil, err
		}
	}
	reader, db, quests, err := readCheckedQuestie(filepath.Join(inputsDir, QuestieFile), release, placement)
	if err != nil {
		return nil, fmt.Errorf("release %s: %w", release, err)
	}
	db.WriteJson(filepath.Join(inputsDir, QuestieFile))
	WriteQuestieQuests(filepath.Join(inputsDir, QuestieQuestsFile), quests)
	*version = release
	return reader, nil
}

func readCheckedQuestie(file, release string, placement *NpcPlacement) (*questieReader, *WowDatabase, map[int32]*QuestieQuest, error) {
	reader, err := readQuestieRelease(release, placement)
	if err != nil {
		return nil, nil, nil, err
	}
	db, quests, err := reader.database(overrides.EnchantTrainers)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := linksHaveItems(db); err != nil {
		return nil, nil, nil, err
	}
	return reader, db, quests, checkItemCount(file, db)
}

// An error when db has under 90% of the items of the committed file it replaces: a source that changes how it is
// written can lose items without an error.
func checkItemCount(file string, db *WowDatabase) error {
	existing, err := os.ReadFile(file)
	if err != nil {
		return nil // No file to compare with.
	}
	if held := len(ReadDatabaseFromJson(string(existing)).Items); len(db.Items) < held*9/10 {
		name := filepath.Base(file)
		return fmt.Errorf("gives sources to %d items and %s holds %d: check how it reads, or delete %s to take it", len(db.Items), name, held, name)
	}
	return nil
}

// GitHub redirects releases/latest to the release's tag.
func latestQuestieRelease() (string, error) {
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Head("https://github.com/Questie/QuestieDB/releases/latest")
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	release, ok := strings.CutPrefix(path.Base(resp.Header.Get("Location")), "v")
	if !ok {
		return "", fmt.Errorf("no release behind releases/latest: %s", resp.Status)
	}
	return release, nil
}

// A commit that changes none of the sources keeps the pin.
func updateAllTheThings(inputsDir string, placement *NpcPlacement, questie *questieReader, version *string, latest bool) error {
	commit := *version
	if latest {
		out, err := runGit("ls-remote", allTheThingsURL, "HEAD")
		if err != nil {
			return err
		}
		if commit, _, _ = strings.Cut(out, "\t"); commit == "" {
			return errors.New("no commit behind HEAD")
		}
	}
	files, err := readAllTheThingsFiles(commit)
	if err != nil {
		return err
	}
	items, err := parseAllTheThings(files, placement)
	if err != nil {
		return fmt.Errorf("commit %s: %w", commit, err)
	}
	db, err := allTheThingsDatabase(items, questie)
	if err != nil {
		return fmt.Errorf("commit %s: %w", commit, err)
	}
	file := filepath.Join(inputsDir, AllTheThingsFile)
	if existing, err := os.ReadFile(file); err == nil && string(existing) == string(db.toJsonBytes()) {
		return nil
	}
	if err := checkItemCount(file, db); err != nil {
		return fmt.Errorf("commit %s: %w", commit, err)
	}
	db.WriteJson(file)
	*version = commit
	return nil
}

// Adds the row of each quest the AllTheThings file names to the quests file, for its zone, items and classes.
func addAllTheThingsQuests(inputsDir string, questie *questieReader) error {
	file := filepath.Join(inputsDir, AllTheThingsFile)
	if _, err := os.Stat(file); err != nil {
		return nil
	}
	questsPath := filepath.Join(inputsDir, QuestieQuestsFile)
	quests := ReadQuestieQuests(questsPath)
	held := len(quests)
	for _, item := range ReadDatabaseFromJson(tools.ReadFile(file)).Items {
		for _, source := range item.Sources {
			quest := source.GetQuest()
			if quest == nil || quests[quest.Id] != nil {
				continue
			}
			row, err := questie.quests.row(int(quest.Id))
			if err != nil {
				return err
			}
			if row == nil {
				continue
			}
			if quests[quest.Id], err = questie.readQuest(row); err != nil {
				return err
			}
		}
	}
	if len(quests) > held {
		WriteQuestieQuests(questsPath, quests)
	}
	return nil
}
