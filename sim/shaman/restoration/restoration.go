package restoration

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

func RegisterRestorationShaman() {
	core.RegisterAgentFactory(
		proto.Player_RestorationShaman{},
		proto.Spec_SpecRestorationShaman,
		func(character *core.Character, options *proto.Player, _ *proto.Raid) core.Agent {
			return NewRestorationShaman(character, options)
		},
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_RestorationShaman)
			if !ok {
				panic("Invalid spec value for Restoration Shaman!")
			}
			player.Spec = playerSpec
		},
	)
}

func NewRestorationShaman(character *core.Character, options *proto.Player) *RestorationShaman {
	classOptions := options.GetRestorationShaman().GetOptions().GetClassOptions()

	selfBuffs := shaman.SelfBuffs{
		ShieldProcrate: classOptions.GetShieldProcrate(),
		ImbueMH:        classOptions.GetImbueMh(),
		ImbueMHSwap:    classOptions.GetImbueMhSwap(),
	}

	resto := &RestorationShaman{
		Shaman: shaman.NewShaman(character, options.TalentsString, selfBuffs),
	}

	// if resto.HasMHWeapon() {
	// 	resto.ApplyEarthlivingImbueToItem(resto.GetMHWeapon())
	// }

	return resto
}

type RestorationShaman struct {
	*shaman.Shaman
}

func (resto *RestorationShaman) GetShaman() *shaman.Shaman {
	return resto.Shaman
}

func (resto *RestorationShaman) Reset(sim *core.Simulation) {
	resto.Shaman.Reset(sim)
}
func (resto *RestorationShaman) GetMainTarget() *core.Unit {
	// TODO: make this just grab first player that isn't self.
	target := resto.Env.Raid.GetFirstTargetDummy()
	if target == nil {
		return &resto.Unit
	} else {
		return &target.Unit
	}
}

func (resto *RestorationShaman) Initialize() {
	// resto.CurrentTarget = resto.GetMainTarget()

	// // Has to be here because earthliving can cast hots and needs Env to be set to create the hots.
	// procMask := core.ProcMaskUnknown
	// if resto.HasMHWeapon() {
	// 	procMask |= core.ProcMaskMeleeMH
	// }
	// resto.RegisterEarthlivingImbue(procMask)

	resto.Shaman.Initialize()
	resto.RegisterHealingWave()
	resto.RegisterLesserHealingWave()
	resto.RegisterChainHeal()
}

func (resto *RestorationShaman) ApplyTalents() {
	resto.Shaman.ApplyTalents()
}
