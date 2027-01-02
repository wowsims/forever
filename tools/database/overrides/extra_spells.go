package overrides

// A spell the store carries although no class, item, enchant or set bonus reaches it. Reason and
// Source weigh the same as an Override's, and the generator refuses an entry without a reason.
type Extra struct {
	SpellID        int32
	Reason         string
	Source         string
	SpellDataGroup string // "racials" puts the row in the racials spell data group of a partial update; empty follows its class family.
}

// The spells the generator adds to the store's roots by hand.
var ExtraSpells = []Extra{
	{SpellID: 16979, Reason: "Bear form Feral Charge", Source: "game files"},
	{SpellID: 414924, Reason: "Cat form Feral Charge", Source: "game files"},
	{SpellID: 21178, Reason: "Bear Form (Passive2), the bear forms' threat; neither form's row names it", Source: "Spell 21178"},
	{SpellID: 1328829, Reason: "Poised, the druid's Feral Combat passive; its subtext reads Passive, not Rank N, and its buff 1328827 follows through the $1328827s1 token", Source: "Spell 1328829"},
	{SpellID: 414647, Reason: "Lacerate's weapon hit, which every rank casts by script; no row links it to the ranks", Source: "EV-0033"},
	{SpellID: 1293697, Reason: "Demonic Brand's Shadow damage when a demon consumes the brand; nothing links it to the talent", Source: "Spell 1293697 description"},
	{SpellID: 1293698, Reason: "Demonic Brand's Fire damage when a demon consumes the brand; nothing links it to the talent", Source: "Spell 1293698 description"},
	{SpellID: 1328570, Reason: "Holy Binding's self heal; nothing links it to the talent", Source: "Spell 1328570"},
	{SpellID: 1249755, Reason: "Summoning Disorientation, a 6 sec stun; no skill line row reaches it and no summon row triggers it", Source: "Spell 1249755"},
	{SpellID: 22703, Reason: "Inferno Effect, what the Infernal of Inferno (1122) deals as it lands; the summon names only the creature", Source: "EV-0353"},
	{SpellID: 19483, Reason: "Immolation, the aura of the Infernal of Inferno (1122); its hit 20153 follows as its trigger", Source: "EV-0353"},
	{SpellID: 12281, Reason: "Weaponmaster's sword proc, which grants the extra attack 1257049 and states its ICD; no row links it to the talent 1290261", Source: "Spell 12281"},
	{SpellID: 1328825, Reason: "Poised, the rogue passive; its subtext reads Passive, so no ladder names it", Source: "Spell 1328825"},
	{SpellID: 415429, Reason: "Hunter Pet Scaling, the hunter pet's passive and its auto attack damage; the pet abilities' Beast Training lines do not carry it", Source: "Spell 415429"},
	{SpellID: 1293586, Reason: "Hunter Guardian Hawk Pet Scaling 01, the passive of Summon Hawk's hawk; the summon does not name it", Source: "Spell 1293586"},
	{SpellID: 416189, Reason: "Warlock Pet Scaling, the demons' passive and its auto attack damage; 1337545 has its name and neither states a rank, so no ladder names either", Source: "Spell 416189"},
	{SpellID: 1337545, Reason: "Warlock Pet Scaling, the demons' spell damage against a creature type", Source: "Spell 1337545"},
	// Enchant Weapon - Revelation 8217: its proc spell 1248806 names no trigger, and each class with
	// spells to crit has a buff of its own, which the sim picks by the wearer's class.
	{SpellID: 1248808, Reason: "Revelation, the mage buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323377, Reason: "Revelation, the priest buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323392, Reason: "Revelation, the warlock buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323400, Reason: "Revelation, the druid buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323410, Reason: "Revelation, the hunter buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323418, Reason: "Revelation, the shaman buff of enchant 8217", Source: "owner decision"},
	{SpellID: 1323419, Reason: "Revelation, the paladin buff of enchant 8217", Source: "owner decision"},
	// Shoot, the wand's autorepeat: no class row names it, and the mage, priest and warlock reach it through the equipped wand.
	{SpellID: 5019, Reason: "Shoot, the wand autorepeat of the mage, priest and warlock", Source: "owner decision"},
	// Rockbiter Weapon Proc, the threat Rockbiter Weapon (Passive) adds to each melee hit: a script
	// effect of the passive casts it, so no row names it.
	{SpellID: 20871, Reason: "Rockbiter Weapon Proc, the threat of the shaman's Rockbiter Weapon", Source: "owner decision"},
	{SpellID: 439440, Reason: "Windfury Weapon's extra attack, which the combat log reports each Windfury Weapon hit under; the rank's 16361 casts it by script, and no row links it to the imbue", Source: "EV-0012"},
	{SpellID: 9591, Reason: "Acid Spit, cast by the Emerald Dragon Whelp (creature 8776) that Dragon's Call 13049 summons; a creature's spells are on the server, so no row links it", Source: "EV-0021"},
	// The spells Shahram (creature 10718) casts once per summon by Blackblade of Shahram's 16602. A
	// creature's spells are on the server, so no row links them.
	{SpellID: 16596, Reason: "Flames of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	{SpellID: 16597, Reason: "Curse of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	{SpellID: 16598, Reason: "Will of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	{SpellID: 16599, Reason: "Blessing of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	{SpellID: 16600, Reason: "Might of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	{SpellID: 16601, Reason: "Fist of Shahram, cast by Shahram (creature 10718) that Blackblade of Shahram 16602 summons", Source: "EV-0125"},
	// The spells the Battle Chicken (creature 8836) casts, which Gnomish Battle Chicken's 13166 summons. A
	// creature's spells are on the server, so no row links them.
	{SpellID: 13168, Reason: "Chicken Fury, cast by the Battle Chicken (creature 8836) that Gnomish Battle Chicken 13166 summons", Source: "EV-0241"},
	{SpellID: 23060, Reason: "Battle Squawk, cast by the Battle Chicken (creature 8836) that Gnomish Battle Chicken 13166 summons", Source: "EV-0241"},
	// The spells the Arcanite Dragonling (creature 12473) casts, which Arcanite Dragonling's 19804 summons. A
	// creature's spells are on the server, so no row links them.
	{SpellID: 9658, Reason: "Flame Buffet, cast by the Arcanite Dragonling (creature 12473) that Arcanite Dragonling 19804 summons", Source: "EV-0270"},
	{SpellID: 8873, Reason: "Flame Breath, cast by the Arcanite Dragonling (creature 12473) that Arcanite Dragonling 19804 summons", Source: "EV-0270"},
	// The spell the Onyxia Whelpling (creature 269862) casts, which Matron's Call's 1305718 summons. A
	// creature's spells are on the server, so no row links it.
	{SpellID: 1305748, Reason: "Fireball, cast by the Onyxia Whelpling (creature 269862) that Matron's Call 1305718 summons", Source: "EV-0307"},
	// The spells Onyxia (creature 10184) casts on her tank in her first ground phase, which the Onyxia
	// encounter's AI casts. A creature's spells are on the server, so no row links them.
	{SpellID: 19983, Reason: "Cleave, cast by Onyxia (creature 10184) in place of a swing", Source: "EV-0294"},
	{SpellID: 18435, Reason: "Flame Breath, cast by Onyxia (creature 10184) on her tank", Source: "EV-0294"},
	{SpellID: 18500, Reason: "Wing Buffet, cast by Onyxia (creature 10184) on her tank", Source: "EV-0294"},
	// The spells two raid items cast by script.
	{SpellID: 1306677, Reason: "Bulwark of Lost Seasons 278216's Nature damage; its trigger 1306676 names only 1306675", Source: "Spell 1306677"},
	{SpellID: 1306678, Reason: "Bulwark of Lost Seasons 278216's Shadow damage; its trigger 1306676 names only 1306675", Source: "Spell 1306678"},
	{SpellID: 1306679, Reason: "Bulwark of Lost Seasons 278216's Frost damage; its trigger 1306676 names only 1306675", Source: "Spell 1306679"},
	{SpellID: 1306683, Reason: "Rumination 278218's main-hand strike; no row links it to the sword's 1306682", Source: "Spell 1306683"},
	{SpellID: 1306684, Reason: "Rumination 278218's off-hand strike; no row links it to the sword's 1306682", Source: "Spell 1306684"},
	{SpellID: 1311703, Reason: "Seal of Command's Echo for Unsealed Wrath; the talent's tooltip names only Echo of Fury", Source: "Spell 1311703"},
	{SpellID: 1311704, Reason: "Seal of Righteousness's Echo for Unsealed Wrath; the talent's tooltip names only Echo of Fury", Source: "Spell 1311704"},
	{SpellID: 1311705, Reason: "Seal of Justice's Echo for Unsealed Wrath; the talent's tooltip names only Echo of Fury", Source: "Spell 1311705"},
	{SpellID: 1328198, Reason: "Seal of Light's Echo for Unsealed Wrath; the talent's tooltip names only Echo of Fury", Source: "Spell 1328198"},
	{SpellID: 1328206, Reason: "Seal of Wisdom's Echo for Unsealed Wrath; the talent's tooltip names only Echo of Fury", Source: "Spell 1328206"},
	// Eureka!, the gnome racial: a row per class, each scoping its mods to that class's abilities,
	// which the sim picks by the gnome's class.
	{SpellID: 1259812, Reason: "Eureka!, the rogue row of the gnome racial", Source: "owner decision", SpellDataGroup: "racials"},
	{SpellID: 1259813, Reason: "Eureka!, the warrior row of the gnome racial", Source: "owner decision", SpellDataGroup: "racials"},
	{SpellID: 1259817, Reason: "Eureka!, the mage row of the gnome racial", Source: "owner decision", SpellDataGroup: "racials"},
	{SpellID: 1259821, Reason: "Eureka!, the warlock row of the gnome racial", Source: "owner decision", SpellDataGroup: "racials"},
	{SpellID: 1259823, Reason: "Eureka!, the priest row of the gnome racial", Source: "owner decision", SpellDataGroup: "racials"},
	{SpellID: 1260189, Reason: "Touch of the Grave, the warrior, paladin and rogue aura of the undead racial", Source: "Spell 1260189", SpellDataGroup: "racials"},
	{SpellID: 1260201, Reason: "Touch of the Grave, the aura of the undead racial for the other classes", Source: "Spell 1260201", SpellDataGroup: "racials"},
	{SpellID: 1260198, Reason: "Touch of the Grave, the drain the undead racial's auras cast; no row links it to them", Source: "Spell 1260198", SpellDataGroup: "racials"},
}
