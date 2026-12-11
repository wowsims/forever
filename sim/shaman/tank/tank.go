package tank

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

func RegisterTankShaman() {
	core.RegisterAgentFactory(
		proto.Player_TankShaman{},
		proto.Spec_SpecTankShaman,
		func(character *core.Character, options *proto.Player, _ *proto.Raid) core.Agent {
			return NewTankShaman(character, options)
		},
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_TankShaman)
			if !ok {
				panic("Invalid spec value for Tank Shaman!")
			}
			player.Spec = playerSpec
		},
	)
}

func NewTankShaman(character *core.Character, options *proto.Player) *TankShaman {
	classOptions := options.GetTankShaman().Options.ClassOptions

	selfBuffs := shaman.SelfBuffs{
		ShieldProcrate: classOptions.ShieldProcrate,
		ImbueMH:        classOptions.ImbueMh,
		ImbueMHSwap:    classOptions.ImbueMhSwap,
	}

	tank := &TankShaman{
		Shaman: shaman.NewShaman(character, options.TalentsString, selfBuffs),
	}

	// Shamans do not dual wield, so only the main hand swings.
	tank.EnableAutoAttacks(tank, core.AutoAttackOptions{
		MainHand:       tank.WeaponFromMainHand(),
		AutoSwingMelee: true,
	})

	if !tank.HasMHWeapon() {
		tank.SelfBuffs.ImbueMH = proto.ShamanImbue_NoImbue
	}

	healingModel := options.HealingModel
	if healingModel != nil {
		if healingModel.InspirationUptime > 0.0 {
			buffs.ApplyInspiration(tank.GetCharacter(), healingModel.InspirationUptime)
		}
	}

	return tank
}

type TankShaman struct {
	*shaman.Shaman
}

func (tank *TankShaman) GetShaman() *shaman.Shaman {
	return tank.Shaman
}

// The melee crit cap counts Elemental Devastation's crit as taken. The buff is up for almost every
// swing, and the sheet shows its crit only while it is up.
func (tank *TankShaman) ModifyMeleeCritCap(info *proto.MeleeCritCapInfo) {
	info.SpecOffset += tank.ElementalDevastationCritPercent()
}

func (tank *TankShaman) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
	tank.Shaman.AddRaidBuffs(raidBuffs)
}

func (tank *TankShaman) ApplyTalents() {
	tank.Shaman.ApplyTalents()
}

func (tank *TankShaman) Initialize() {
	tank.Shaman.Initialize()
}

func (tank *TankShaman) Reset(sim *core.Simulation) {
	tank.Shaman.Reset(sim)
}
