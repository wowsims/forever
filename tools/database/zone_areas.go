package database

import (
	"database/sql"
	"fmt"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

type areaGroupMember struct {
	GroupID int32
	AreaID  int32
}

type areaTableRow struct {
	ID       int32
	Name     string
	ParentID int32
}

// Adds each zone's kinds of area from AreaGroupMember. A repeated name folds into the zone already listed.
func LoadZoneAreas(db *WowDatabase, dbHelper *DBHelper) error {
	members, err := LoadRows(dbHelper.db, `SELECT AreaGroupID, AreaID FROM AreaGroupMember ORDER BY AreaGroupID, AreaID`,
		func(rows *sql.Rows) (areaGroupMember, error) {
			var m areaGroupMember
			return m, rows.Scan(&m.GroupID, &m.AreaID)
		})
	if err != nil {
		return fmt.Errorf("loading AreaGroupMember: %w", err)
	}
	areas, err := LoadRows(dbHelper.db, `SELECT ID, AreaName_lang, ParentAreaID FROM AreaTable`,
		func(rows *sql.Rows) (areaTableRow, error) {
			var a areaTableRow
			return a, rows.Scan(&a.ID, &a.Name, &a.ParentID)
		})
	if err != nil {
		return fmt.Errorf("loading AreaTable: %w", err)
	}
	applyZoneAreas(db.Zones, members, areas)
	return nil
}

func applyZoneAreas(zones map[int32]*proto.UIZone, members []areaGroupMember, areas []areaTableRow) {
	byID := make(map[int32]areaTableRow, len(areas))
	zoneByName := map[string]int32{}
	for _, zone := range zones {
		if existing, ok := zoneByName[zone.Name]; !ok || zone.Id < existing {
			zoneByName[zone.Name] = zone.Id
		}
	}
	for _, area := range areas {
		byID[area.ID] = area
	}
	topLevelByName := map[string]int32{}
	for _, area := range areas {
		if existing, ok := topLevelByName[area.Name]; area.ParentID == 0 && (!ok || area.ID < existing) {
			topLevelByName[area.Name] = area.ID
		}
	}

	for _, m := range members {
		areaType := spelldata.AreaTypeOfGroup(m.GroupID)
		area, known := byID[m.AreaID]
		if areaType == proto.AreaType_AreaTypeUnknown || !known {
			continue
		}

		zoneID := m.AreaID
		if _, present := zones[zoneID]; !present {
			if named, ok := zoneByName[area.Name]; ok {
				zoneID = named
			} else if top, ok := topLevelByName[area.Name]; ok {
				zoneID = top
			}
			if _, present := zones[zoneID]; !present {
				zones[zoneID] = &proto.UIZone{Id: zoneID, Name: area.Name}
				zoneByName[area.Name] = zoneID
			}
		}
		zone := zones[zoneID]
		if !slices.Contains(zone.AreaTypes, areaType) {
			zone.AreaTypes = append(zone.AreaTypes, areaType)
			slices.Sort(zone.AreaTypes)
		}
	}
}

// Sets each zone's parent from the game files' AreaTable, when the parent is a zone too.
func LoadZoneParents(db *WowDatabase, dbHelper *DBHelper) error {
	parents, err := loadIDMap(dbHelper, `SELECT ID, ParentAreaID FROM AreaTable WHERE ParentAreaID != 0`, "area parents")
	if err != nil {
		return err
	}
	for id, zone := range db.Zones {
		if _, listed := db.Zones[parents[id]]; listed {
			zone.ParentZoneId = parents[id]
		}
	}
	return nil
}

// Adds to each zone's areas those of every zone it lies in, since a sub-zone counts in game as each zone around it
// too (EV-0315). Runs after LoadZoneParents.
func InheritZoneAreas(db *WowDatabase) {
	own := make(map[int32][]proto.AreaType, len(db.Zones))
	for id, zone := range db.Zones {
		own[id] = slices.Clone(zone.AreaTypes)
	}
	for id, zone := range db.Zones {
		seen := map[int32]bool{id: true}
		for parent := db.Zones[zone.ParentZoneId]; parent != nil && !seen[parent.Id]; parent = db.Zones[parent.ParentZoneId] {
			seen[parent.Id] = true
			for _, areaType := range own[parent.Id] {
				if !slices.Contains(zone.AreaTypes, areaType) {
					zone.AreaTypes = append(zone.AreaTypes, areaType)
				}
			}
		}
		slices.Sort(zone.AreaTypes)
	}
}

// Adds to each consumable's zone stats the zones that lie in one they name, since a zone's bonus holds anywhere inside
// it. Runs after LoadZoneParents.
func ExpandZoneStats(db *WowDatabase) {
	for _, consumable := range db.Consumables {
		for _, entry := range consumable.ZoneStats {
			named := slices.Clone(entry.ZoneIds)
			for id, zone := range db.Zones {
				if slices.Contains(named, zone.ParentZoneId) && !slices.Contains(entry.ZoneIds, id) {
					entry.ZoneIds = append(entry.ZoneIds, id)
				}
			}
			slices.Sort(entry.ZoneIds)
		}
	}
}

// Sets each zone's instance type from the game files' Map table.
func LoadZoneInstanceTypes(db *WowDatabase, dbHelper *DBHelper) error {
	types, err := LoadAreaInstanceTypes(dbHelper)
	if err != nil {
		return err
	}
	for id, zone := range db.Zones {
		zone.InstanceType = proto.InstanceType(types[id])
	}
	return nil
}
