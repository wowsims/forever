//go:build with_db

// Only include this file in the build when we specify the 'with_db' tag.
// Without the tag, the database will start out completely empty.
package core

import (
	"github.com/wowsims/forever/assets/database"
	"github.com/wowsims/forever/sim/core/proto"
)

func init() {
	db := database.Load()
	WITH_DB = true

	simDB := &proto.SimDatabase{
		Items:                    make([]*proto.SimItem, len(db.Items)),
		Enchants:                 make([]*proto.SimEnchant, len(db.Enchants)),
		ItemEffectRandPropPoints: db.ItemEffectRandPropPoints,
		RandomSuffixes:           db.RandomSuffixes,
		Consumables:              db.Consumables,
		SpellEffects:             db.SpellEffects,
	}

	for i, item := range db.Items {
		simDB.Items[i] = &proto.SimItem{
			Id:               item.Id,
			Name:             item.Name,
			Type:             item.Type,
			ArmorType:        item.ArmorType,
			WeaponType:       item.WeaponType,
			HandType:         item.HandType,
			RangedWeaponType: item.RangedWeaponType,
			PseudoStats:      item.PseudoStats,
			WeaponSpeed:      item.WeaponSpeed,
			QualityModifier:  item.QualityModifier,
			SpellSchool:      item.SpellSchool,
			Unique:           item.Unique,
			LimitCategory:    item.LimitCategory,
			LimitQuantity:    item.LimitQuantity,
			SetName:          item.SetName,
			SetId:            item.SetId,
			ClassAllowlist:   item.ClassAllowlist,
			ScalingOptions:   item.ScalingOptions,
			ItemEffects:      item.ItemEffects,
		}
	}

	for i, enchant := range db.Enchants {
		simDB.Enchants[i] = &proto.SimEnchant{
			EffectId:       enchant.EffectId,
			UnitStats:      enchant.UnitStats,
			WeaponDamage:   enchant.WeaponDamage,
			EnchantEffects: enchant.EnchantEffects,
			Name:           enchant.Name,
			Type:           enchant.Type,
			EnchantType:    enchant.EnchantType,
			ExtraTypes:     enchant.ExtraTypes,
			ProcKind:       enchant.ProcKind,
		}
	}

	addToDatabase(simDB)
}
