package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

type APLValueAutoSwingTime struct {
	APLDurationValue
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoSwingTime_SwingType
}

func (rot *APLRotation) newValueAutoSwingTime(config *proto.APLValueAutoSwingTime, _ *proto.UUID) APLValue {
	return &APLValueAutoSwingTime{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoSwingTime) GetDuration(sim *Simulation) time.Duration {
	switch value.autoType {
	case proto.APLValueAutoSwingTime_MainHand:
		return max(0, value.unit.AutoAttacks.MainhandSwingSpeed())
	case proto.APLValueAutoSwingTime_OffHand:
		return max(0, value.unit.AutoAttacks.OffhandSwingSpeed())
	case proto.APLValueAutoSwingTime_Ranged:
		return max(0, value.unit.AutoAttacks.RangedSwingSpeed())
	case proto.APLValueAutoSwingTime_Wand:
		return value.unit.Wand.swingSpeed()
	}
	// defaults to 0
	return 0
}
func (value *APLValueAutoSwingTime) String() string {
	return "Auto Swing Time"
}

type APLValueAutoTimeToNext struct {
	APLDurationValue
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoAttackType
}

func (rot *APLRotation) newValueAutoTimeToNext(config *proto.APLValueAutoTimeToNext, _ *proto.UUID) APLValue {
	return &APLValueAutoTimeToNext{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoTimeToNext) GetDuration(sim *Simulation) time.Duration {
	switch value.autoType {
	case proto.APLValueAutoAttackType_MeleeAuto:
		return max(0, value.unit.AutoAttacks.NextAttackAt()-sim.CurrentTime)
	case proto.APLValueAutoAttackType_MainHandAuto:
		return max(0, value.unit.AutoAttacks.MainhandSwingAt()-sim.CurrentTime)
	case proto.APLValueAutoAttackType_OffHandAuto:
		return max(0, value.unit.AutoAttacks.OffhandSwingAt()-sim.CurrentTime)
	case proto.APLValueAutoAttackType_RangedAuto:
		return max(0, value.unit.AutoAttacks.NextRangedAttackAt()-sim.CurrentTime)
	case proto.APLValueAutoAttackType_WandAuto:
		return value.unit.Wand.timeToNext(sim)
	}
	// defaults to Any
	nextAt := value.unit.AutoAttacks.NextAnyAttackAt()
	if shotAt, wanding := value.unit.Wand.nextShotAt(); wanding {
		// With no autos running the swing times are unset (0), not a next swing.
		if value.unit.AutoAttacks.anyEnabled() {
			nextAt = min(nextAt, shotAt)
		} else {
			nextAt = shotAt
		}
	}
	return max(0, nextAt-sim.CurrentTime)
}
func (value *APLValueAutoTimeToNext) String() string {
	return "Auto Time To Next"
}

type APLValueAutoTimeSinceLast struct {
	APLDurationValue
	DefaultAPLValueImpl
	unit     *Unit
	autoType proto.APLValueAutoAttackType
}

func (rot *APLRotation) newValueAutoTimeSinceLast(config *proto.APLValueAutoTimeSinceLast, _ *proto.UUID) APLValue {
	return &APLValueAutoTimeSinceLast{
		unit:     rot.unit,
		autoType: config.AutoType,
	}
}
func (value *APLValueAutoTimeSinceLast) GetDuration(sim *Simulation) time.Duration {
	var swingValue time.Duration
	switch value.autoType {
	case proto.APLValueAutoAttackType_MeleeAuto:
		swingValue = sim.CurrentTime - value.unit.AutoAttacks.MainhandPreviousSwing()
		if value.unit.AutoAttacks.oh.enabled {
			swingValue = min(swingValue, sim.CurrentTime-value.unit.AutoAttacks.OffhandPreviousSwing())
		}
	case proto.APLValueAutoAttackType_MainHandAuto:
		swingValue = sim.CurrentTime - value.unit.AutoAttacks.MainhandPreviousSwing()
	case proto.APLValueAutoAttackType_OffHandAuto:
		swingValue = sim.CurrentTime - value.unit.AutoAttacks.OffhandPreviousSwing()
	case proto.APLValueAutoAttackType_RangedAuto:
		swingValue = sim.CurrentTime - value.unit.AutoAttacks.PreviousRangedAttack()
	case proto.APLValueAutoAttackType_WandAuto:
		swingValue = value.unit.Wand.timeSinceLast(sim)
	// defaults to Any
	default:
		swingValue = sim.CurrentTime - value.unit.AutoAttacks.MainhandPreviousSwing()
		if value.unit.AutoAttacks.oh.enabled {
			swingValue = min(swingValue, sim.CurrentTime-value.unit.AutoAttacks.OffhandPreviousSwing())
		}
		if value.unit.AutoAttacks.ranged.enabled {
			swingValue = min(swingValue, sim.CurrentTime-value.unit.AutoAttacks.PreviousRangedAttack())
		}
		if value.unit.Wand != nil {
			swingValue = min(swingValue, value.unit.Wand.timeSinceLast(sim))
		}
	}

	return swingValue
}
func (value *APLValueAutoTimeSinceLast) String() string {
	return "Auto Time Since Last"
}
