package elemental

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

func RegisterElementalShaman() {
	core.RegisterAgentFactory(
		proto.Player_ElementalShaman{},
		proto.Spec_SpecElementalShaman,
		func(character *core.Character, options *proto.Player, _ *proto.Raid) core.Agent {
			return NewElementalShaman(character, options)
		},
	)
}

func NewElementalShaman(character *core.Character, options *proto.Player) *ElementalShaman {
	eleOptions := options.GetElementalShaman().Options

	selfBuffs := shaman.SelfBuffs{
		ShieldProcrate: eleOptions.ClassOptions.ShieldProcrate,
		ImbueMH:        eleOptions.ClassOptions.ImbueMh,
		ImbueMHSwap:    eleOptions.ClassOptions.ImbueMhSwap,
	}

	ele := &ElementalShaman{
		Shaman: shaman.NewShaman(character, options.TalentsString, selfBuffs),
	}

	//Some spells use weapon damage (Unleash Wind, ...)
	ele.EnableAutoAttacks(ele, core.AutoAttackOptions{
		MainHand:       ele.WeaponFromMainHand(),
		AutoSwingMelee: false,
	})

	return ele
}

type ElementalShaman struct {
	*shaman.Shaman
}
