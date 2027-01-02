package overrides

import "github.com/wowsims/forever/sim/core/proto"

// The loot of a raid boss, or of a raid's trash, the game files and AtlasLoot do not list. An encounter whose loot comes
// from a group or a chest, trash, and Multiple NPCs, for a drop whose NPCs are not known, have no NPC and show their name.
type BossLoot struct {
	Npc   int32
	Name  string
	Zone  int32
	Items []int32
}

const (
	barrowDeeps = 16871
	hyjalSummit = 16597
	onyxiasLair = 2159
)

// gen_db -gen=db refuses an item AtlasLoot already lists a drop for outside database.DropZonesNotInForever, so an entry
// goes once AtlasLoot holds it. A TierTokens token gives its drop to the set pieces it buys and keeps none.
//
// An encounter preset can use the boss's zone before the loot is recorded here.
// Loot coverage is incomplete for Sonya Darkhallow, Umbrinoth, Torment of the Sayaad and The Wild King. Sonya
// Darkhallow's loot is the Cache of the Warden her death leaves, and Del'lynar Songwood's is his circlet and
// Del'lynar's Effects. Nythus the Dreambound's is the Dreambound Cache his death leaves, listed under his NPC.
var RaidBossDrops = []BossLoot{
	{
		Npc:  259913,
		Name: "Umbrinoth",
		Zone: barrowDeeps,
		Items: []int32{
			278608, // Demonhide Harness
			278613, // Pit Lord Pauldrons
			278655, // Felclaw Gauntlets
			278678, // Drazhuul, Harvester of Empires
			278685, // Armplates of Dominion
			278913, // Umbrinoth's Heart
			278915, // Pauldrons of Shattered Summits
			278917, // Drape of the Black March
			278922, // Legion Commander Mantle
			278923, // Grips of Tortured Worlds
			278924, // Mooncrusher Handguards
			278925, // Skullforged Pauldrons
			278926, // Fallen World Girdle
			278946, // Deepburn Mantle
			278948, // Destructive Bindings
			278951, // Darklash Girdle
			278956, // Doomseer Breastplate
			278970, // Legwraps of Gathering Flame
			278972, // Hood of Fractured Halls
			278973, // Warhide Vest
			278974, // Dreadbound Sabatons
			278985, // Felbrand
			278986, // Defiance Waistcord
			278988, // Legionmaster's Handgrips
			278989, // Worldbreaker Belt
			278990, // Left Tusk of Umbrinoth
			280573, // Right Tusk of Umbrinoth
		},
	},
	{
		Npc:  259867,
		Name: "Chillhowl",
		Zone: barrowDeeps,
		Items: []int32{
			18204,  // Eskhandar's Pelt
			278555, // Deepscar Knucklebreaker
			278607, // Auroral Epaulets
			278611, // Legguards of Bitter Cold
			278615, // Crown of the Hollow Queen
			278616, // Winterhide Cinch
			278656, // Snowrunners
			278657, // Deepwell Armguards
			278666, // Crystalstring Hornbow
			279493, // Chillhowl's Dominion
		},
	},
	{
		Npc:  259866,
		Name: "Well of Sorrow",
		Zone: barrowDeeps,
		Items: []int32{
			278661, // Hexcalibur
			278667, // Sorrow's Reflection
			278927, // Purified Loop
			278928, // Manaflow Bracers
			278929, // Moonmist Mask
			278930, // Stillwater Striders
			278931, // Breastplate of the Drowned Moon
			278932, // Undertow Legplates
			278933, // Riptide Pendant
			279495, // Leggings of Overwhelming Power
		},
	},
	{
		Npc:  259907,
		Name: "Amethrax",
		Zone: barrowDeeps,
		Items: []int32{
			278614, // Strataspike
			278658, // Crystalline Rampart
			278662, // Garb of Endless Gleam
			278663, // Cabochon-Stitched Leggings
			278914, // Crystalheart Skullcap
			278918, // Gemcutter's Grips
			278919, // Pulsewalker Boots
			278920, // Talusguard Legplates
			278921, // Ring of Violet Diamonds
			279494, // Vambraces of Echoing Stone
		},
	},
	{
		Npc:  259902,
		Name: "Khalith the Dreadspinner",
		Zone: barrowDeeps,
		Items: []int32{
			278659, // Webwoven Sash
			278660, // Twin Fang Mantle
			278664, // Gallowsbough
			278934, // Dreadspun Legwraps
			278935, // Scarletfang Vest
			278936, // Mask of the Dreadmother
			278938, // Venomclasp Gauntlets
			278939, // The Hanging Thread
			278942, // Gravesilk Mantle
			279496, // Broodweaver's Sabatons
		},
	},
	{
		Npc:  259904,
		Name: "Elder Tangleclaw",
		Zone: barrowDeeps,
		Items: []int32{
			278668, // The Tangleclaw
			278669, // Blackmaw Chopper
			278947, // Hands of the Ancestors
			278958, // Greatbear Legguards
			278959, // Skyhowl Spaulder
			278960, // Crown of the Blackmaw
			278961, // Earthshaker Sabatons
			278962, // Omenfur Pelt
			278963, // Totem of Elders
			279497, // Warbelt of the Wildlord
		},
	},
	{
		Npc:  259906,
		Name: "Darlissa",
		Zone: barrowDeeps,
		Items: []int32{
			278556, // Sayaadstep Sandals
			278670, // Edge of Obsession
			278916, // Waistguard of Hidden Splendor
			278964, // Darlissa's Embrace
			278965, // Lover's Guile
			278966, // Footpads of Secret Trysts
			278967, // Kilt of Eternal Devotion
			278968, // Mantle of Desire
			278969, // Idol of Primal Attraction
			279498, // Locket of Forbidden Love
		},
	},
	{
		Npc:  259911,
		Name: "Del'lynar Songwood",
		Zone: barrowDeeps,
		Items: []int32{
			278940, // Circlet of Preserved Moments
		},
	},
	{
		Name: "Del'lynar's Effects",
		Zone: barrowDeeps,
		Items: []int32{
			278665, // Riftbite
			278671, // Parallax
			278937, // Flickerstep Treads
			278941, // Songwood Grasps
			278943, // Bracers of Elsewhere
			278945, // The Uncertain Circle
			278971, // Gloves of Distant Self
			278975, // Inverted Stopwatch
			279499, // Paradox Band
		},
	},
	{
		Npc:  259905,
		Name: "Ravus",
		Zone: barrowDeeps,
		Items: []int32{
			279034, // Corrupted Gloves of the Warden
			279035, // Corrupted Gloves of the Sentinel
			279036, // Corrupted Gloves of the Harbinger
		},
	},
	{
		Name: "Cache of the Warden",
		Zone: barrowDeeps,
		Items: []int32{
			269027, // Sonya's Darkened Glaive
			278944, // Waistguard of the Inexorable
			278957, // Buriza-Do Kyanon
			278976, // Footpads of Final Judgment
			278977, // Nightwarden Bindings
			278978, // Bracers of Unending Watch
			278979, // Warden's Resolve
			278980, // Hunter's Trophy
			278981, // Signet of Darkhallow
			279037, // Corrupted Leggings of the Warden
			279038, // Corrupted Leggings of the Sentinel
			279039, // Corrupted Leggings of the Harbinger
			279503, // Talons of the Iron Raven
		},
	},
	{
		Npc:  249790,
		Name: "Bandalar, Summit Guardian",
		Zone: hyjalSummit,
		Items: []int32{
			18202,  // Eskhandar's Left Claw
			278202, // Dreampiercer
			278203, // Moonwoven Leggings
			278204, // Wildkeeper's Cord
			278205, // Longwatch Handguards
			278206, // Dreamcaller's Visage
			278207, // Ironoak Breastplate
			278208, // Seed of Eternity
			278209, // Bandalar's Grasp
			278210, // Moonwake Bands
			278211, // Grovewalker Treads
			278212, // Mantle of the Greatstag
			278213, // Stormroot Bindings
			278214, // Rootbreaker Boots
			278215, // Drape of the Black Thorn
			278496, // Starbreaker Gauntlets
			278509, // Vest of the Lightless Sky
			278513, // Belt of Fallen Kingdoms
			278519, // Votive Ring
		},
	},
	{
		Npc:  250070,
		Name: "Old Gloomlurker",
		Zone: hyjalSummit,
		Items: []int32{
			278226, // Wand of Forgotten Wails
			278227, // Dreadmire Hatchet
			278413, // Mirewoven Mitts
			278414, // Miststalker Leggings
			278416, // Belt of Faded Steps
			278417, // Helm of the Murkwatch
			278418, // Suffocating Gauntlets
			278419, // Old Gloomlurker Eye
			278420, // Robe of Unseen Whispers
			278421, // Spaulders of Lost Paths
			278422, // Gloomhide Chestguard
			278424, // Girdle of the Drowned
			278425, // Patient Terror Pauldrons
			278426, // Gloomrunner's Ring
			278503, // Boots of Hidden Tracks
			278508, // Last Seer's Handwraps
			278510, // Thunderwake Handguards
			278514, // Shroud of Bygone Thrones
		},
	},
	{
		Npc:  250081,
		Name: "Vaelorian",
		Zone: hyjalSummit,
		Items: []int32{
			278218, // Rumination
			278254, // Footwraps of the Fallen Watch
			278255, // Echoesworn Brigandine
			278256, // Belt of Endless Marches
			278257, // Spiritbound Wristguards
			278258, // Greathelm of the Colossus
			278259, // Phantom Commander Cloak
			278260, // Wraithfang Knives
			278263, // Spritewing Mantle
			278264, // Vaelorian's Clutches
			278266, // Legionstriders
			278267, // Legguards of the Last Stand
			278268, // Girdle of Living Granite
			278269, // Basaltus' Seal
			278498, // Astraea's Promise
			278520, // Moonscribe Trousers
			278526, // Pauldrons of Zin-Azshari
			278539, // Astral Veil
			279489, // Starcaller Cord
		},
	},
	{
		Npc:  257638,
		Name: "Sylvestris Dusksong",
		Zone: hyjalSummit,
		Items: []int32{
			18203,  // Eskhandar's Right Claw
			278219, // Featherstorm Longbow
			278220, // Stormwraith's Talon
			278272, // Belt of Restorative Gales
			278273, // Roostkeeper's Visage
			278274, // Summitrider Footpads
			278275, // Cuirass of the Broken Oath
			278277, // Huntmaster's Gauntlets
			278278, // Libram of the Wild Sky
			278280, // Tempestwing Circlet
			278294, // Dusksong Dungarees
			278295, // Girdle of Soothing Winds
			278296, // Aerieguard Breastplate
			278297, // Thundercrest Pauldrons
			278298, // Skywarden Pendant
			278499, // Kindred Bands
			278537, // Great-Horn Gauntlets
			278546, // Shockseed Amulet
			278547, // Nighthunt Signet
		},
	},
	{
		Npc:  249787,
		Name: "Anara Chillwind",
		Zone: hyjalSummit,
		Items: []int32{
			278221, // Eventide Blade
			278299, // Robe of Veiled Stars
			278300, // Astral Bindings
			278301, // Phasewalkers
			278302, // Crown of the Crescent Hunt
			278303, // Shattering Star Girdle
			278304, // Prism of Duality
			278305, // Wand of Pale Light
			278306, // Moonstep Slippers
			278307, // Starshaper Vestments
			278308, // Moonsplitter Cord
			278309, // Starfall Leggings
			278310, // Gauntlets of Lunar Resolve
			278311, // Ring of Last Light
			278500, // Convergence Plate
			278524, // Moon Guard Warhelm
			278538, // Oath of Elune
			278540, // Starlight Throwing Knives
			279487, // Shoulders of the First Priestess
		},
	},
	{
		Npc:  250074,
		Name: "Tracker Stillwind",
		Zone: hyjalSummit,
		Items: []int32{
			278224, // Yjn'raathma, Sword of the Still Wind
			278389, // Wildweave Pants
			278390, // Godhunter Grips
			278393, // Primeval Beast Girdle
			278410, // Spaulders of the King's Hunt
			278412, // Cloak of the Unerring
			278451, // Crown of Vigilance
			278502, // Stillwind's Bindings
			279040, // Corrupted Boots of the Warden
			279041, // Corrupted Boots of the Sentinel
			279042, // Corrupted Boots of the Harbinger
		},
	},
	{
		Npc:  250076,
		Name: "Ancient of Decay",
		Zone: hyjalSummit,
		Items: []int32{
			272403, // Valiant's Waistguard
			278216, // Bulwark of Lost Seasons
			278217, // Wyr'raendor, the Rotcleaver
			278236, // Robe of Withered Boughs
			278237, // Mask of Festering Madness
			278238, // Thornrot Treads
			278239, // Grips of Fading Life
			278240, // Rootbound Girdle
			278247, // Hood of Twisted Renewal
			278248, // Leggings of Forgotten Duty
			278250, // Sporebloom Bracers
			278251, // Blightbark Hauberk
			278253, // Fallen Grove Sabatons
			278270, // Decayer's Drape
			278271, // Seed of Unreason
			278497, // Cord of Ancient Burden
			278511, // Kaldorei Resistance Leggings
			279484, // Shawl of the Seventh Vision
			279485, // Gloves of Unbound Thought
			279486, // Dynastic Breastplate
		},
	},
	{
		Npc:  250077,
		Name: "Kathris",
		Zone: hyjalSummit,
		Items: []int32{
			278229, // Soulrip Staff
			278445, // Vambraces of Bound Spirit
			278449, // Tunic of the Restless
			278450, // Phantomspeaker Mask
			278453, // Whisperchain Amulet
			278463, // Shriekstep Slippers
			278474, // Legplates of Mourning
			278505, // Shackles of Lost Sisters
			279028, // Corrupted Pauldrons of the Warden
			279029, // Corrupted Pauldrons of the Sentinel
			279030, // Corrupted Pauldrons of the Harbinger
		},
	},
	{
		Name: "Council of Thorns",
		Zone: hyjalSummit,
		Items: []int32{
			278392, // Grovemender's Cinch
			278407, // Gloves of Flourishing Grace
			278409, // Ashleaf Treads
			278411, // Legplates of Predatory Instinct
			278443, // Leggings of Ancient Council
			278446, // Cloak of the Verdant Conclave
			278447, // Sacred Glade Talwar
			278454, // Astralthorn Dagger
			278455, // Footwraps of Serenity
			278456, // Rootbinder's Boots
			278457, // Starsong Circlet
			278458, // Bracers of Natural Order
			278459, // Direclaw Greaves
			278460, // Idol of the Wild Court
			278506, // Ring of Root and Star
			278522, // Footpads of the Sisterhood
			279488, // Nightsaber Leggings
			279490, // Vanguard Greathelm
		},
	},
	{
		Npc:  250078,
		Name: "Nythus the Dreambound",
		Zone: hyjalSummit,
		Items: []int32{
			266151, // Twisted Bough of the World Tree
			278394, // Drake Root Pauldrons
			278395, // Band of the Bound Wyrm
			278405, // Despair's End
			278408, // Chaps of Faded Reverie
			278429, // Dreambound Husk
			278441, // Dreamless Sky Epaulets
			278444, // Boots of Emerald Lightning
			278448, // Lucid Slumber Leggings
			278452, // Warplate of Burden
			278461, // Secare'alas, Edge of Shattering Skies
			278464, // Gloves of Bitter Service
			278473, // Sky-Shorn Bracers
			278475, // Gorget of Remorse
			278476, // Bark of the Scale
			278507, // Dream Prison Shackles
		},
	},
	{
		Npc:  250079,
		Name: "Valdrus Blackthorne",
		Zone: hyjalSummit,
		Items: []int32{
			278427, // Worldspine Maul
			278477, // Sorlandris, Branch of a Thousand Shapes
			278478, // Temerabor, Greatsword of Reckoning
			278481, // Final Bloom Spaulders
			278486, // Mortal King Legguards
			278487, // Wild God's Favor
			278488, // Thaloruun, Crown of the Wild King
			278495, // King's Covenant
			279024, // Corrupted Chestguard of the Warden
			279025, // Corrupted Chestguard of the Sentinel
			279026, // Corrupted Chestguard of the Harbinger
			279482, // Mantle of Malignant Ascension
			280205, // Cloak of Wild Majesty
			280207, // Amalgamation Splitter
			280208, // Bracers of the Unmade King
			280209, // Gloves of Stolen Divinity
			280210, // Ritualforged Breastplate
			280211, // Bracers of Borrowed Power
			280212, // Band of Fallen Ambition
			280213, // Darkened Apotheosis Signet
			291869, // Wild God's Blessing
		},
	},
	{
		Npc:  253861,
		Name: "Elder Minderel",
		Zone: hyjalSummit,
		Items: []int32{
			278222, // Beastbreaker
			278223, // Fang of the Forlorn
			278312, // Frozen Shoulderpads
			278313, // Cowl of Winter's Grace
			278314, // Chain of the Dark Elder
			278315, // Helm of the Unbreakable
			278316, // Froststride Sabatons
			278317, // Shroud of Vitality
			278318, // Headdress of Enduring Faith
			278319, // Leggings of the White Summit
			278320, // Waistband of Ala'ro
			278321, // Snowdrift Bindings
			278322, // Bearclaw Bracers
			278323, // Great Bear's Mark
			278480, // Foreststalker Treads
			278501, // Blackthorne Boots
			278541, // Vest of Unshackled Beasts
			278542, // Dreamsap Wristguards
			278544, // Wildfang Chainmail
		},
	},
	{
		Npc:  250075,
		Name: "Gharalis the Abyssal",
		Zone: hyjalSummit,
		Items: []int32{
			278228, // Halberd of Regret
			278428, // Cincture of Possession
			278430, // Rothide Handguards
			278431, // Pauldrons of the Hollow God
			278432, // Helm of the Empty Vessel
			278433, // Loop of Lingering Echoes
			278434, // Specterskin Bracers
			278435, // Bands of the Abyss
			278436, // Leggings of Borrowed Flesh
			278438, // Soulwake Gauntlets
			278439, // Monolith Sabatons
			278440, // Totem of The Undergrove
			278442, // Sunken Spaulders
			278504, // Gharalis' Nightmare
			278545, // Dawnbloom Bracers
			279491, // Stagspeaker Sash
			279492, // Boots of Gentle Rain
			280206, // Abysswalker Greathammer
		},
	},
	{
		Name: "Trash",
		Zone: barrowDeeps,
		Items: []int32{
			278991, // Ancient Verdict
			278992, // Barrow Bastion
			279511, // Rootsilk Cuffs
			279512, // Ring of Feral Hunger
		},
	},
	{
		Name: "Trash",
		Zone: hyjalSummit,
		Items: []int32{
			279513, // Dream's Divide
			279514, // Springtide Sash
			279515, // Howling Peak Helm
			279516, // Overgrowth Leggings
			279517, // Frost Giant Belt
			279518, // Nordrassil's Ward
			279519, // Gift of Cenarius
		},
	},
	{
		Name: "Multiple NPCs",
		Zone: barrowDeeps,
		Items: []int32{
			18259, // Formula: Enchant Weapon - Spell Power
			18260, // Formula: Enchant Weapon - Healing Power
		},
	},
	{
		Name: "Multiple NPCs",
		Zone: hyjalSummit,
		Items: []int32{
			18259, // Formula: Enchant Weapon - Spell Power
			18260, // Formula: Enchant Weapon - Healing Power
		},
	},
	{
		Npc:  10184,
		Name: "Onyxia",
		Zone: onyxiasLair,
		Items: []int32{
			228162, // Deceit
			228165, // Dragonslayer's Javelin
			228166, // Key to the Kingdom
			278548, // Sash of the Broodmother
			278549, // Bracers of Royal Authority
			278550, // Regent's Veil
			278551, // Matron's Call
			278552, // Grips of Influence
			278553, // Prestor's Stride
			279031, // Corrupted Helm of the Warden
			279032, // Corrupted Helm of the Sentinel
			279033, // Corrupted Helm of the Harbinger
			279047, // Black Court Bindings
		},
	},
}

// The tier tokens, by the slot of the piece each buys. A vendor trades a token for its slot's piece of each
// TierTokenSets set its AllowableClass covers. No link from a token to its pieces in game files. ItemExtendedCost names
// each token as a cost, but not the item it buys.
var TierTokens = map[int32]proto.ItemType{
	279024: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Warden
	279025: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Sentinel
	279026: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Harbinger
	279028: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Warden
	279029: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Sentinel
	279030: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Harbinger
	279031: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Warden
	279032: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Sentinel
	279033: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Harbinger
	279034: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Warden
	279035: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Sentinel
	279036: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Harbinger
	279037: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Warden
	279038: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Sentinel
	279039: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Harbinger
	279040: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Warden
	279041: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Sentinel
	279042: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Harbinger
}

// The sets whose listed pieces TierTokens buys. Their crafted pieces share the slots, and the sets do not list them.
var TierTokenSets = []int32{
	2098, // Manaflare Regalia
	2099, // Grimstitch Armor
	2100, // Demonheart Raiment
	2101, // Wildstalker Armor
	2102, // Battlegear of Glory
	2103, // Battleplate of Glory
	2104, // Vestments of Conviction
	2105, // Raiments of Conviction
	2106, // Justice Battlegear
	2107, // Justice Armor
	2108, // Justice Battleplate
	2109, // The Spiritcaller
	2110, // The Spiritcaller's Rage
	2111, // The Spiritcaller's Storm
	2112, // Grovekeeper Raiment
	2113, // Grovekeeper Rage
	2114, // Grovekeeper Eclipse
	2115, // Grovekeeper Ferocity
}
