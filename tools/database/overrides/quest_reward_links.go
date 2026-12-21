package overrides

// Reward links QuestieDB lacks, as item id to the ids of the quests that reward it. Each quest's name, zone, side and
// classes come from its QuestieDB row as for QuestieDB's own links. UnlistedQuests
// gives the name of a quest QuestieDB has no row for, or a row with no name.
// gen_db -gen=sources refuses an entry whose item QuestieDB has no row for, one whose quest is in neither, and one
// QuestieDB already links, so an entry goes once QuestieDB holds it.
//
// Left out until checked in game, since only one side's quest is listed while the other side has a quest of the same
// name: 18807 Helm of Latent Power (Horde 7668, and Skyfury Gauntlets lists both sides) and 259890 Deep-Sea Waders
// (Horde 91610, and the Alliance 89228 more likely rewards 259891 Berdun's Trusty Rifle). Also left out: 13811, 13812
// and 19065, whose listed quests (5530, 5532, 7741) are marked not implemented, and 191481, whose listing is an
// achievement (15637), not a quest.
var QuestRewardLinks = map[int32][]int32{
	20133:  {8258, 97169},  // Skyfury Gauntlets
	259892: {86777},        // Feardred's Cleansed Amulet
	260166: {86777},        // Rageroar's Best Club
	260168: {86813},        // Mourner's Shroud
	260169: {86813},        // Amice of Sorrow
	260171: {86813},        // Timbermaw Prayer Beads
	260172: {91685},        // Assassin's Dagger
	260178: {91685},        // Honor Guard's Plate
	260179: {91685},        // Barkwoven Belt
	260180: {89037},        // Scout's Dagger
	260181: {89037},        // Sentinel's Plate
	260182: {89037},        // Elunar Belt
	260183: {86814},        // Sacred Bangle
	260184: {86814},        // Cliff Walker's Cinch
	260185: {86814},        // Hippogryph Hide Boots
	260186: {91548},        // Darkblade
	260195: {91548},        // Headdress of the Damned
	260196: {91548},        // Belt of Shadows
	260201: {89053},        // Highborne Memory Crystal
	260207: {89053},        // Staff of Archmage Selwyn
	260208: {88813},        // Prelate's Orb
	260209: {88813},        // Truesong's Hammer
	260210: {89015, 91611}, // A Bigger Shield
	260211: {89015, 91611}, // Panic Hands
	260212: {89015, 91611}, // Bad Hat
	260213: {92069},        // Great Bear Claw
	260214: {92069},        // Staff of Wild Beasts
	260215: {92069},        // Wild Malleus
	260216: {92065},        // Ouroboros Ring
	260217: {92065},        // Eagle's Head Signet
	260219: {92065},        // Engraved Band
	260308: {93269},        // Hyjal Postal Clasp
	269741: {91696},        // Scented Runewood Brooch
	270069: {679},          // Mindslicer
	270070: {202},          // Madman's Blade
	270071: {202},          // Dark Hearted Hammer
	270072: {504},          // Alterac Assassin's Gloves
	270073: {673},          // Stromgarde Cuffs
	270076: {611},          // Tidal Bracers
	270077: {611},          // Undertow Legguards
	270079: {680},          // Witchdoctor's Dress
	270080: {685},          // Arathi Armbands
	270082: {646},          // Ceremonial Gown
	270083: {646},          // Blooded Pants
	270084: {208},          // Master Hunter's Wand
	270085: {208},          // Master Hunter's Spellsword
	270086: {1166},         // Oversized Ogre's Mittens
	270087: {1166},         // Thick Ogre's Belt
	270088: {762},          // Thane's Hammer
	270089: {762},          // Ironforge Agent's Gloves
	270090: {613},          // Beggar's Leggings
	270091: {613},          // Seadog's Battered Cuffs
	270092: {608},          // Blackwater Scimitar
	270093: {608},          // Blackwater Cap
	270094: {1172},         // Black Whelp Boots
	270096: {206},          // Rebel Breastplate
	270097: {206},          // Archer's Leggings
	270100: {614, 8551},    // Freebooter's Armband
	270101: {836},          // Gnomish Floatation Device
	270102: {648},          // Projectile Redirectors
	270103: {648},          // Reloading Assist Armbands
	270104: {3062},         // Stonewalker's Slippers
	270105: {3062},         // Protector's Armguards
	270106: {7850},         // Vicious Throwing Stars
	270107: {7850},         // Bloodstained Longbow
	270108: {7850},         // Bloodied Longmace
	270109: {618, 8554},    // Smotts' Pinky Ring
	270110: {618, 8554},    // First Mate's Armguards
	270111: {7847},         // Forest Troll Leggings
	270112: {2994},         // Gryphon Rider's Crop
	270113: {7701},         // Singed Cloth Robe
	270114: {3463},         // Dragonscale Pants
	270118: {4242},         // Cindercloth Gown
	270119: {7201},         // Dark Iron Signet
	270122: {4491},         // Yesterday's Pants
	270123: {4126, 4134},   // Ragnar's Favorite Hat
	270126: {4132},         // Conqueror's Pendant
	270127: {7441},         // Incanter's Pantaloons
	270225: {7862},         // Jewel of the Guard Captain
	270276: {2994},         // Cleansed Vilebranch Icon
	271801: {93128},        // Abandoned Ferocity
	271803: {93196},        // Greatstaff of the Necrokhans
	271805: {93128},        // Thrice-Damned Effigy
	271810: {93574},        // Corpsefeeder's Shedding
	271811: {93574},        // Clacking Carapace Spaulders
	271812: {93574},        // Discarded Circlet
	272179: {96060},        // Greatsword of Great Pasts
	272181: {96060},        // Phantasmal Shiv
	272184: {93609},        // Amulet of Vengeance
	272185: {93609},        // Amulet of Forgiveness
	272186: {93404},        // Overgrown Cuffs
	273800: {96077},        // Thomas's Ring
	274035: {95611},        // Staghide Drape
	274383: {96558},        // Kanai's Knife
	274384: {96558},        // Illegible Dogtags
	274386: {96558},        // Toy Soldier
	274391: {96422},        // Formula: Enchant Off-Hand - Superior Intellect
	274392: {96422},        // Formula: Enchant Off-Hand - Excellent Spirit
	274395: {96422},        // Formula: Enchant Shield - Excellent Stamina
	274400: {96422},        // Formula: Enchant Shield - Critical Strike
	274718: {92189},        // Lost Veteran's Sabatons
	274719: {90854},        // Forgotten Trompers
	274720: {90854},        // Abandoned Boots
	274721: {95769},        // Tattered Sandals
	274919: {94877},        // Neophyte's Wand
	274920: {94877},        // Twilight Carver
	274938: {94679},        // Gnollhide Tunic
	274939: {94679},        // Southern Watch Leggings
	274940: {94679},        // Unbalanced Fighting Stick
	274941: {94679},        // Bristle Hills Mystic Robe
	274942: {94533},        // Bristlepelt Vest
	274943: {94533},        // Gnoll Crusher Leggings
	274944: {94533},        // Bloodsnout Striker
	274946: {94533},        // Gnollblood Robe
	274948: {95267},        // Bottle of Powderfuse Port
	274955: {94556},        // Clobrok's Block Rock
	275028: {96015},        // Twilight Mine Light
	275044: {95063},        // Bloodsport Band
	275045: {95063},        // Ogre Horn Ring
	275046: {94890},        // Twilight Overlord Drape
	275049: {94890},        // Farholde Bastion
	275050: {94768},        // Cloak of the Cult
	275291: {95107},        // Staff of the Deeproar
	275293: {95107},        // Barkskin Scepter
	275296: {95107},        // Deadwood Boomstick
	275347: {92591, 92592}, // Lichbane
	275390: {95273},        // Shallow Bindings
	275434: {95273},        // Murkborn Girdle
	275438: {92449},        // Greaves of Mourning
	275439: {95027},        // Blunderflame Bone Bow
	275441: {92609},        // Cremation Longbow
	275630: {96003},        // Depleted Eye of Influence
	275645: {92533},        // Reforged Spear
	275647: {92533},        // Cleansed Ritual Kris
	275648: {92533},        // Purified Gnarlybark Staff
	275649: {93547},        // Bramblebark Barrier
	275666: {93127},        // Whitemane's Plateau
	275668: {93127},        // Summit Drape
	275669: {96676},        // Punchy's Punchers
	275671: {96676},        // Field Agent Beverage
	275685: {96676},        // Stormwind Intelligence Seal
	275698: {92329},        // Yaely's Mending Tool
	275700: {92329},        // Glaive Thrower Muffler
	275701: {92329},        // Copper Plated Pipe
	275708: {93444},        // Ghansurok Hide Tunic
	275711: {93444},        // Chimaera Wing Cape
	275715: {93383},        // Rocket Pilot Gloves
	275736: {93848},        // Horn of Ve'han
	275737: {93848},        // Hermit's Pauldron
	275738: {99670},        // Jereman's Bauble
	275739: {93848},        // Wild Wristguards
	275740: {93848},        // Ring of Nature's Cycles
	275741: {93848},        // Ketharas' Linked Belt
	275742: {91794},        // Demonbane Blade
	275827: {96674},        // Wool-Stitched Waistband
	275831: {96252},        // Highfeather Bangle
	275832: {95316},        // Crowfeather Tunic
	275833: {95316},        // Bristlecone Cloak
	275836: {95318},        // Acolyte Blade
	275837: {96322},        // Felflick's Fire Flicker
	275838: {96322},        // Dirtwalker Pendant
	276102: {95912},        // Bladewind
	276105: {95882},        // Scoutmaster's Eyepatch
	276332: {97007},        // Abigail's Hope
	276333: {97007},        // Sawyer Family Seal
	276334: {97007},        // Hand-Hewn Buckler
	276335: {96983},        // Polished Doomguard Edge
	276336: {96983},        // Yashiro's Spirit Bead
	276337: {97010},        // Thaelemaches' Talisman
	276338: {93615},        // Claw of Shalla'kal
	276339: {93617},        // Cured Staghide Leggings
	276341: {95026},        // Plaguecrusher Greaves
	276754: {92959},        // Sunderbark Vigil
	276900: {96812},        // Denric's Dog Tags
	276901: {96812},        // Uncle's Heroism
	276902: {96812},        // Youngster's First Bow
	276904: {96609},        // Shimmerwine Spirits
	277202: {84394},        // Artifact Seeker's Pendant
	277207: {78830},        // Well-Weathered Cloak
	277208: {79242},        // Determined Band
	277209: {78830},        // Ponderous Loop
	277211: {95385},        // Dudd's Thinkin' Cap
	277215: {96999},        // Plain Handwraps
	277216: {92878},        // Cross-Stitched Cord
	277220: {92878},        // Shabby Spaulders
	277221: {92878},        // Grimtotem Naturalist's Tunic
	277222: {96999},        // War Painted Cuffs
	277223: {79242},        // Traveled Gloves
	277235: {79242},        // Soldier's Visor
	277236: {79970},        // Pauldrons of Vindication
	277253: {92858},        // Staff of Brutal Cunning
	277256: {95384},        // Dudd's Second-Favorite Wand
	277559: {97271},        // Shen'dralar Relic
	277979: {97386, 97405}, // Mauler's Mutton
	277980: {97386, 97405}, // Ogre Bone
	277981: {97386, 97405}, // Souvenir Ogre Tooth
	279893: {92070},        // Nama's Cherished Necklace
	279901: {95790},        // Expeditionary Legplates
	279931: {95790},        // Lost Researcher's Hood
	279932: {97049},        // Slime-Resistant Shroud
	280605: {79442, 96016}, // Tidebringer's Claw
	280607: {79442, 96016}, // Lightning's Grasp
	280696: {79442, 96016}, // Elementalist's Guard
	281259: {87451},        // Stonard Stompers
	281260: {87451},        // Ancestral Waistcord
	281261: {87494},        // Crystal-flecked Cord
	281262: {87494},        // Crystal-flecked Waistguard
	281275: {97378},        // Mantle of Scaleslaying
	281276: {97378},        // Pauldrons of Scaleslaying
	281277: {97378},        // Shoulders of Scaleslaying
	281278: {97378},        // Shoulderplates of Scaleslaying
	281279: {97490},        // Hailgiant's Fists
	281280: {97490},        // Mountain Climbers
	281281: {97490},        // Frost's Whisper Pendant
	281286: {97987},        // High Order Pendant
	281287: {97988},        // Windshaper Pendant
	281288: {97987, 97988}, // Shen'dorei Signet
	281298: {98203},        // Ti'ik's Tattered Trousers
	281299: {98203},        // Profane Ritual Robes
	281301: {98203},        // Sacrificial Shackles
	281302: {98205},        // Whelpscale Necklace
	281303: {98205},        // Bleached Scale Vest
	281308: {98233},        // Jameson's Backup Sword
	281320: {98310},        // Rune-Etched Ring
	281321: {98310},        // Giantstone Medallion
	281538: {97404},        // Matriarch's Mantle
	281539: {97404},        // Bear Fur Cowl
	281586: {92446},        // Elderwild Construction Hammer
	281587: {92446},        // Greatflank Flayer
	281588: {92446},        // Nature's Cull
	281636: {84394},        // Museum Keeper's Chain
	281637: {84394},        // Antique Bulwark
	282707: {98685},        // Arcanum of Binding
	286408: {99187},        // Sword of Mourning
	287074: {7840},         // Lard's Lunch Slicer
	287076: {8282},         // Noggle's Razorblade
}

// Names for quests QuestRewardLinks names that QuestieDB has no row for, or a row with no name, as quest id to name.
// A nameless row still gives the quest's side and zone. gen_db -gen=sources refuses a quest QuestieDB names, so an
// entry goes once QuestieDB holds the name.
var UnlistedQuests = map[int32]string{
	96422: "Dust to Dust",
}
