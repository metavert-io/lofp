package engine

import (
	"context"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/metavert-io/lofp/internal/gameworld"
)

// SpellDef defines a spell in the game.
type SpellDef struct {
	ID          int
	Name        string
	School      string
	Level       int
	ManaCost    int
	CastTime    int    // seconds
	Effect      string // "damage", "heal", "defense", "buff", "utility"
	DmgMin      int
	DmgMax      int
	HealMin     int
	HealMax     int
	DefBonus    int
	DmgType     string        // "heat", "cold", "electric", "crushing", ""
	Duration    time.Duration // seconds; 0 = instant/permanent
	MaxDuration time.Duration //how long we can 'stack' spells  not everything can be stacked
	Family      string        // "", "agility", "strength", "armor", etc.
	Ticks       int           // number of ticks for periodic effects
	TickSpeed   time.Duration //if used it adds how many seconds between each tick of the effect.  Otherwise it uses duration and removes a tick each time.
	MaxTargets  int
	Trait       string
	Component   string
	Effects     map[StatID]time.Duration //going to move effects to the definition of the spell, so that we can have a single source of truth for what effects a spell has and how long they last

	StatusType StatID
	StatusMsg  string
}

// spellRegistry holds all defined spells.
var spellRegistry []SpellDef

func init() {
	// Conjuration (100-144)
	conj := []SpellDef{
		{ID: 100, Name: "Flame Bolt", School: "Conjuration", Level: 1, ManaCost: 3, CastTime: 3, Effect: "damage", DmgMin: 3, DmgMax: 12, DmgType: "heat", StatusMsg: "{caster} [hurl,hurls] a flaming bolt at {target}!"},
		{ID: 101, Name: "Force Blade", School: "Conjuration", Level: 3, ManaCost: 5, CastTime: 3, Effect: "damage", DmgMin: 5, DmgMax: 18, DmgType: "force", StatusMsg: "{caster} [unleash,unleashes] a powerful blast of air from [your,their] hand, striking {target} with incredible force!"},
		{ID: 102, Name: "Mystic Armor", School: "Conjuration", Level: 5, ManaCost: 8, CastTime: 3, Effect: "defense", DefBonus: 20, Duration: 30 * time.Minute, Family: "armor", StatusType: DefensiveBuff, StatusMsg: "A glowing outline of armor appears around {target}."},
		{ID: 103, Name: "Lightning Bolt", School: "Conjuration", Level: 7, ManaCost: 10, CastTime: 3, Effect: "damage", DmgMin: 8, DmgMax: 30, DmgType: "electric", StatusMsg: "{caster} [hurl,hurls] a bolt of lightning at {target}!"},
		{ID: 105, Name: "Globe of Protection", School: "Conjuration", Level: 15, ManaCost: 20, CastTime: 3, Effect: "defense", DefBonus: 50, Duration: 90 * time.Minute, MaxDuration: 6 * time.Hour, Family: "armor", StatusType: DefensiveBuff, StatusMsg: "A brilliant prismatic globe encircles {target}."},
		{ID: 106, Name: "Summon Fire Elemental", School: "Conjuration", Level: 12, ManaCost: 25, CastTime: 5, Effect: "summon", Component: "garnet"},
		{ID: 107, Name: "Summon Air Elemental", School: "Conjuration", Level: 12, ManaCost: 25, CastTime: 5, Effect: "summon", Component: "opal"},
		{ID: 108, Name: "Summon Water Elemental", School: "Conjuration", Level: 12, ManaCost: 25, CastTime: 5, Effect: "summon", Component: "aquamarine"},
		{ID: 109, Name: "Summon Gargoyle", School: "Conjuration", Level: 16, ManaCost: 30, CastTime: 5, Effect: "summon", Component: "diamond"},
		{ID: 112, Name: "Call Meteor", School: "Conjuration", Level: 20, ManaCost: 30, CastTime: 4, Effect: "damage", DmgMin: 25, DmgMax: 60, DmgType: "heat", StatusMsg: "{caster} [point,points] to the sky. A moment later, a meteor screeches from the heavens and hammers {target}!"},
		{ID: 113, Name: "Light", School: "Conjuration", Level: 1, ManaCost: 2, CastTime: 2, Effect: "buff", Family: "light", Duration: 30 * time.Minute, MaxDuration: 28 * time.Hour, StatusType: LightBuff, StatusMsg: "A soft light surrounds {target}."},
		{ID: 114, Name: "Mystic Key", School: "Conjuration", Level: 2, ManaCost: 10, CastTime: 5, Effect: "utility"},
		{ID: 115, Name: "Shockwave", School: "Conjuration", Level: 4, ManaCost: 6, CastTime: 3, Effect: "damage", DmgMin: 4, DmgMax: 15, DmgType: "crushing", StatusMsg: "{caster} [unleash,unleashes] a powerful surge of electricity that slams into {target}!"},
		{ID: 116, Name: "Thunder Call", School: "Conjuration", Level: 21, ManaCost: 28, CastTime: 4, Effect: "damage", DmgMin: 20, DmgMax: 50, DmgType: "force", StatusMsg: "{caster} [beckon,beckons] to the sky. The storm clouds overhead shudder in response, and then a streak of lightning is unleashed from above that strikes {target} down amidst a peal of deafening thunder."},
		{ID: 117, Name: "Call Fire", School: "Conjuration", Level: 8, ManaCost: 12, CastTime: 3, Effect: "damage", DmgMin: 10, DmgMax: 25, DmgType: "heat", StatusMsg: "{caster} [call,calls] upon the elemental forces of fire, engulfing {target} in a roaring column of flame!"},
		{ID: 118, Name: "Flaming Sphere", School: "Conjuration", Level: 13, ManaCost: 18, CastTime: 3, Effect: "damage", DmgMin: 15, DmgMax: 40, DmgType: "heat", StatusMsg: "{caster} [shape,shapes] a flaming sphere from the ether and [hurl,hurls] it at {target}!"},
		{ID: 119, Name: "Ice Bolt", School: "Conjuration", Level: 3, ManaCost: 5, CastTime: 3, Effect: "damage", DmgMin: 4, DmgMax: 16, DmgType: "cold", StatusMsg: "{caster} [shape,shapes] a jagged shard of ice from the ether and [hurl,hurls] it at {target}!"},
		{ID: 120, Name: "Frost Ray", School: "Conjuration", Level: 6, ManaCost: 8, CastTime: 3, Effect: "damage", DmgMin: 7, DmgMax: 22, DmgType: "cold", StatusMsg: "{caster} [extend,extends] a hand and [unleash,unleashes] a shimmering ray of bitter cold at {target}!"},
		{ID: 121, Name: "Freezing Sphere", School: "Conjuration", Level: 9, ManaCost: 14, CastTime: 3, Effect: "damage", DmgMin: 10, DmgMax: 30, DmgType: "cold", StatusMsg: "{caster} [form,forms] a freezing sphere from the air and [hurl,hurls] it at {target}!"},
		{ID: 122, Name: "Summon Familiar", School: "Conjuration", Level: 2, ManaCost: 10, CastTime: 5, Effect: "summon", Component: "termite eye"},
		{ID: 123, Name: "Summon Earth Elemental", School: "Conjuration", Level: 12, ManaCost: 25, CastTime: 5, Effect: "summon", Component: "tourmaline stone"},
		{ID: 124, Name: "Inferno Glyph", School: "Conjuration", Level: 20, ManaCost: 25, CastTime: 4, Effect: "damage", DmgMin: 20, DmgMax: 55, DmgType: "heat"},
		{ID: 125, Name: "Thunder Glyph", School: "Conjuration", Level: 10, ManaCost: 15, CastTime: 3, Effect: "damage", DmgMin: 12, DmgMax: 30, DmgType: "electric"},
		{ID: 126, Name: "Ice Glyph", School: "Conjuration", Level: 15, ManaCost: 20, CastTime: 3, Effect: "damage", DmgMin: 15, DmgMax: 40, DmgType: "cold"},
		{ID: 127, Name: "Web", School: "Conjuration", Family: "Retrained", Level: 10, ManaCost: 12, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, DefBonus: -25, StatusMsg: "Thick strands of sticky webbing covers {target}!", StatusType: RestrainedEffect},
		{ID: 130, Name: "Mass Protection", School: "Conjuration", Level: 23, ManaCost: 30, CastTime: 4, Effect: "defense", DefBonus: 25, Duration: 45 * time.Minute, Family: "armor", StatusMsg: "A large white sphere of light encircles {target}."},
		{ID: 131, Name: "Flaming Arrows", School: "Conjuration", Level: 18, ManaCost: 22, CastTime: 3, Effect: "damage", MaxTargets: 4, DmgMin: 15, DmgMax: 35, DmgType: "heat", StatusMsg: "{caster} [conjure,conjures] a flaming arrow and [send,sends] it streaking toward {target}!"},
		{ID: 132, Name: "Chain Lightning", School: "Conjuration", Level: 23, ManaCost: 28, CastTime: 4, Effect: "damage", MaxTargets: 4, DmgMin: 20, DmgMax: 50, DmgType: "electric", StatusMsg: "A bolt of lightning jumps to {target}!"},
		{ID: 133, Name: "Globe of Protection II", School: "Conjuration", Level: 30, ManaCost: 40, CastTime: 4, Effect: "defense", DefBonus: 100, Duration: 90 * time.Minute, MaxDuration: 10 * time.Hour, Family: "armor", StatusMsg: "A brilliant prismatic globe encircles {target}."},
		{ID: 134, Name: "Siryx's Terrible Tentacles", Family: "Retrained", School: "Conjuration", Level: 25, ManaCost: 35, CastTime: 4, Effect: "damage", DmgMin: 20, DmgMax: 55, DmgType: "crushing"},
		{ID: 135, Name: "Storm Blade", School: "Conjuration", Trait: "Storm_Blade", Level: 24, ManaCost: 30, CastTime: 3, Effect: "enchant", Duration: 8 * time.Hour, Family: "enchant", StatusMsg: "Electrical energy crackles around %s for a moment and then subsides."},
		{ID: 136, Name: "Inferno Blade", School: "Conjuration", Trait: "Inferno_Blade", Level: 19, ManaCost: 25, CastTime: 3, Effect: "enchant", Duration: 48 * time.Hour, Family: "enchant", StatusMsg: "Infernal flames dance along the blade of %s for a moment and then fade."},
		{ID: 137, Name: "Winter Blade", School: "Conjuration", Trait: "Winter_Blade", Level: 22, ManaCost: 28, CastTime: 3, Effect: "enchant", Duration: 48 * time.Hour, Family: "enchant", StatusMsg: "A crystalline aura forms around %s for a moment and then dissipates."},
		{ID: 138, Name: "Energy Maelstrom", School: "Conjuration", Level: 31, ManaCost: 45, CastTime: 5, Effect: "damage", DmgMin: 30, DmgMax: 75, DmgType: "electric", StatusType: EnergyMaelstromEffect, StatusMsg: "A swirling vortex of black mists and crackling energy arises!"},
		{ID: 141, Name: "Pyrotechnics", School: "Conjuration", Level: 17, ManaCost: 20, CastTime: 3, Effect: "damage", DmgMin: 12, DmgMax: 35, DmgType: "heat"},
		// TODO: 139 - Sorcerous Summons I (Level 20)
		// TODO: 140 - Sorcerous Summons II (Level 35)
		// TODO: 142 - Cloak of Shadow
		// TODO: 143 - Wish
		// TODO: 144 - Tindareth's Chaotic Summons (Level 28)
	}
	// Enchantment (200-250)
	ench := []SpellDef{
		{ID: 200, Name: "Fear", School: "Enchantment", Level: 1, ManaCost: 3, CastTime: 3, Effect: "debuff", Duration: 5 * time.Second, Ticks: 5, StatusMsg: "{target} [is,are] overcome with fear!", StatusType: FearEffect},
		{ID: 201, Name: "Charm", School: "Enchantment", Level: 3, ManaCost: 8, CastTime: 3, Effect: "debuff", Duration: 5 * time.Second, StatusType: CharmEffect, Ticks: 5, StatusMsg: "{target} [get,gets] a friendly look."},
		{ID: 202, Name: "Enchantment I", School: "Enchantment", Level: 4, ManaCost: 10, CastTime: 1, Effect: "enchant", Family: "enchant", Trait: "ENCHANTMENT_I", Duration: 21 * 24 * time.Hour, StatusMsg: "A soft glow surrounds %s and then sinks into it."},
		{ID: 203, Name: "Enchantment II", School: "Enchantment", Level: 15, ManaCost: 20, CastTime: 1, Effect: "enchant", Family: "enchant", Component: "spider eye", Trait: "ENCHANTMENT_II", Duration: 14 * 24 * time.Hour, StatusMsg: "A brilliant blue glow envelops %s and appears to fuse into its very substance."},
		{ID: 204, Name: "Enchantment III", School: "Enchantment", Level: 30, ManaCost: 30, CastTime: 1, Effect: "enchant", Family: "enchant", Component: "imp toe", Trait: "ENCHANTMENT_III", Duration: 7 * 24 * time.Hour, StatusMsg: "An intense violet glow envelops %s and sinks into its very substance."},
		{ID: 205, Name: "Command", School: "Enchantment", Level: 6, CastTime: 3, Effect: "utility", DefBonus: 50, Duration: 1 * time.Minute, StatusType: DominationEffect},
		{ID: 206, Name: "Domination I", School: "Enchantment", Level: 12, CastTime: 3, Effect: "utility", DefBonus: 150, Duration: 10 * time.Minute, StatusType: DominationEffect},
		{ID: 207, Name: "Strength I", School: "Enchantment", Level: 4, ManaCost: 6, CastTime: 3, Effect: "buff", DefBonus: 10, Duration: 30 * time.Minute, MaxDuration: 28 * time.Hour, Family: "strength", StatusType: StatStrength},
		{ID: 208, Name: "Strength II", School: "Enchantment", Level: 8, ManaCost: 10, CastTime: 3, Effect: "buff", DefBonus: 20, Duration: 45 * time.Minute, MaxDuration: 28 * time.Hour, Family: "strength", StatusType: StatStrength},
		{ID: 209, Name: "Strength III", School: "Enchantment", Level: 16, ManaCost: 18, CastTime: 3, Effect: "buff", DefBonus: 30, Duration: 60 * time.Minute, MaxDuration: 28 * time.Hour, Family: "strength", StatusType: StatStrength},
		{ID: 210, Name: "Haste", School: "Enchantment", Level: 5, ManaCost: 8, CastTime: 3, Effect: "buff", Duration: 4 * time.Minute, Family: "haste", StatusType: HasteBuff, StatusMsg: "{target} [begin,begins] moving with unnatural speed."},
		{ID: 211, Name: "Slow", School: "Enchantment", Level: 5, ManaCost: 8, CastTime: 3, Effect: "debuff", Duration: 4 * time.Minute, Family: "slow", StatusType: SlowDebuff, StatusMsg: "{target} movements become sluggish."},
		{ID: 212, Name: "Mass Invisibility", School: "Enchantment", Level: 25, ManaCost: 30, CastTime: 4, Effect: "buff", Duration: 45 * time.Minute, Family: "invisibility", StatusType: InvisibilityEffect, StatusMsg: "{target} [fade,fades] from sight."},
		{ID: 213, Name: "Bend Space I", School: "Enchantment", Level: 17, ManaCost: 20, CastTime: 3, Effect: "utility"},
		{ID: 214, Name: "Domination II", School: "Enchantment", Level: 24, CastTime: 4, Effect: "utility", DefBonus: 400, Duration: 20 * time.Minute, StatusType: DominationEffect},
		{ID: 215, Name: "Scry", School: "Enchantment", Level: 10, CastTime: 3, Effect: "utility", StatusMsg: "You have a vision..."},
		{ID: 216, Name: "Slumber I", School: "Enchantment", Level: 2, ManaCost: 4, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, Family: "slumber", StatusType: SleepEffect, StatusMsg: "{target} [fall,falls] into a deep slumber."},
		{ID: 217, Name: "Slumber II", School: "Enchantment", Level: 6, ManaCost: 8, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, Family: "slumber", StatusType: SleepEffect, StatusMsg: "{target} [fall,falls] into a deep slumber."},
		{ID: 218, Name: "Slumber III", School: "Enchantment", Level: 18, ManaCost: 20, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, Family: "slumber", StatusType: SleepEffect, StatusMsg: "{target} [fall,falls] into a deep slumber."},
		{ID: 219, Name: "Silence", School: "Enchantment", Level: 7, ManaCost: 10, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, Family: "silence", StatusType: SilenceEffect, StatusMsg: "{target} [is,are] rendered silent."},
		{ID: 220, Name: "Dancing Blade", School: "Enchantment", Level: 1, ManaCost: 3, CastTime: 3, Effect: "damage", DmgMin: 1, DmgMax: 8, DmgType: "slashing", StatusMsg: "An animated blade leaps from [your,{caster}'s] hand and slashes at {target} with expert skill!"},
		{ID: 221, Name: "Dancing Sword", School: "Enchantment", Level: 6, ManaCost: 8, CastTime: 3, Effect: "damage", DmgMin: 1, DmgMax: 13, DmgType: "slashing", StatusMsg: "An animate sword leaps forth from [your,{caster}'s] hand and slashes at {target} with expert skill!"},
		{ID: 222, Name: "Bend Space II", School: "Enchantment", Level: 23, ManaCost: 35, CastTime: 4, Effect: "utility"},
		{ID: 224, Name: "Fly", School: "Enchantment", Level: 11, ManaCost: 15, CastTime: 3, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 8 * time.Hour, StatusType: FlyBuff, StatusMsg: "{target} [feel,feels] lighter."},
		{ID: 225, Name: "Invisibility", School: "Enchantment", Level: 14, ManaCost: 18, CastTime: 3, Effect: "buff", Family: "invisibility", Duration: 35 * time.Minute, StatusType: InvisibilityEffect, StatusMsg: "{target} [fade,fades] from view."},
		{ID: 228, Name: "Identify", School: "Enchantment", Level: 7, ManaCost: 5, CastTime: 3, Effect: "utility"},
		{ID: 229, Name: "Wizard's Armor", School: "Enchantment", Level: 9, ManaCost: 12, CastTime: 3, Effect: "defense", Family: "armor", StatusType: WizardsArmorEffect, Duration: 45 * time.Minute, MaxDuration: 12 * time.Hour, StatusMsg: "{target} [are,is] surrounded by a shimmering aura."},
		{ID: 230, Name: "Disjunction", School: "Enchantment", Level: 21, ManaCost: 30, CastTime: 3, Effect: "utility"},
		{ID: 234, Name: "Spell Shield", School: "Enchantment", Level: 13, ManaCost: 15, CastTime: 3, Effect: "defense", Family: "armor", StatusType: MagicResistance, DefBonus: 25, Duration: 45 * time.Minute, MaxDuration: 12 * time.Hour, StatusMsg: "An antimagical field emanates from {target}."},
		{ID: 235, Name: "Cloak Mind", School: "Enchantment", Level: 22, ManaCost: 25, CastTime: 3, Effect: "defense", DefBonus: 25, Duration: 45 * time.Minute, MaxDuration: 12 * time.Hour, StatusType: PsiResistance, StatusMsg: "A shimmering aura of mental protection surrounds {target}."},
		{ID: 250, Name: "Revelation", School: "Enchantment", Level: 35, CastTime: 3, Effect: "utility"},

		// TODO: 215 - Scry (Level 10)
		// TODO: 223 - Open Astral Gate
		// TODO: 227 - Imprisonment Rune (Level 13)
		// TODO: 231 - Imprison (Level 19)
		// TODO: 232 - Mist Form (Level 20)
		// TODO: 233 - Mich's Hold
		// TODO: 236 - Time Trap
		// TODO: 237 - Warp Mana
		// TODO: 238 - Disintegrate
		// TODO: 239 - Sorcerous Binding I
		// TODO: 239 - Sorcerous Binding II (Conflicting ID)
		// TODO: 242 - Babble
		// TODO: 243 - Charge Wand (Level 26)
		// TODO: 244 - Enchant an Item (Level 31)
		// TODO: 245 - Slime Form (Level 13)
		// TODO: 246 - Yshtarin's Confounding Translocation (Level 29)
		// TODO: 247 - Brain Drain
		// TODO: 248 - Phantom Form (Level 34)

	}
	// Necromancy (301-356)
	necro := []SpellDef{
		{ID: 301, Name: "Turn Undead I", School: "Necromancy", Level: 2, ManaCost: 4, CastTime: 3, Effect: "damage", DmgMin: 3, DmgMax: 8, DmgType: "undead", Duration: 30 * time.Second, StatusMsg: "{target} [is,are] overcome with fear!"},
		{ID: 302, Name: "Turn Undead II", School: "Necromancy", Level: 8, ManaCost: 10, CastTime: 3, Effect: "damage", DmgMin: 6, DmgMax: 15, DmgType: "undead", Duration: 30 * time.Second, StatusMsg: "{target} [is,are] overcome with fear!"},
		{ID: 304, Name: "Turn Undead III", School: "Necromancy", Level: 16, ManaCost: 22, CastTime: 3, Effect: "damage", DmgMin: 10, DmgMax: 25, DmgType: "undead", Duration: 30 * time.Second, StatusMsg: "{target} [is,are] overcome with fear!"},
		{ID: 306, Name: "Animate Skeleton", Effect: "summon", School: "Necromancy", Level: 6, CastTime: 3},
		{ID: 307, Name: "Animate Zombie", Effect: "summon", School: "Necromancy", Level: 10, CastTime: 3},
		{ID: 308, Name: "Control Undead I", School: "Necromancy", Level: 7, CastTime: 3, Effect: "utility", DefBonus: 3, Duration: 5 * time.Minute},
		{ID: 309, Name: "Control Undead II", School: "Necromancy", Level: 13, CastTime: 3, Effect: "utility", DefBonus: 2, Duration: 10 * time.Minute},
		{ID: 310, Name: "Control Undead III", School: "Necromancy", Level: 21, CastTime: 4, Effect: "utility", DefBonus: 1, Duration: 20 * time.Minute},
		{ID: 311, Name: "Speak With Dead", School: "Necromancy", Level: 3, ManaCost: 5, CastTime: 3, Effect: "buff", Duration: 10 * time.Minute, StatusType: SpeakWithDead, StatusMsg: "An otherworldly chime rings from {target}."},
		{ID: 312, Name: "Wail of the Banshee", School: "Necromancy", Level: 20, ManaCost: 30, MaxTargets: 5, CastTime: 4, Effect: "damage", DmgMin: 15, DmgMax: 35, DmgType: "nervous"},
		{ID: 313, Name: "Body Destruction I", School: "Necromancy", Level: 1, ManaCost: 1, MaxTargets: 9, CastTime: 3, Effect: "damage", DmgMin: 3, DmgMax: 10, DmgType: "necrotic", StatusMsg: "{caster} [send,sends] a pulse of dark energy through the flesh of {target}."},
		{ID: 314, Name: "Body Destruction II", School: "Necromancy", Level: 5, ManaCost: 5, CastTime: 3, Effect: "damage", DmgMin: 6, DmgMax: 20, DmgType: "necrotic", StatusMsg: "{caster} [unleash,unleashes] a surge of necromantic energy that withers the flesh of {target}!"},
		{ID: 315, Name: "Body Destruction III", School: "Necromancy", Level: 10, ManaCost: 10, CastTime: 3, Effect: "damage", DmgMin: 12, DmgMax: 35, DmgType: "necrotic", StatusMsg: "{caster} [summon,summons] a devastating torrent of dark energy that ravages the very essence of {target}!"},
		{ID: 316, Name: "Body Restoration I", School: "Necromancy", Level: 1, ManaCost: 1, CastTime: 3, Effect: "heal", HealMin: 5, HealMax: 15, StatusType: StatBodyPoint, StatusMsg: "A gentle pulse of restorative energy flows through {target}, mending wounds."},
		{ID: 317, Name: "Body Restoration II", School: "Necromancy", Level: 5, ManaCost: 5, CastTime: 3, Effect: "heal", HealMin: 10, HealMax: 30, StatusType: StatBodyPoint, StatusMsg: "A powerful surge of restorative energy flows through {target}, knitting together damaged flesh."},
		{ID: 318, Name: "Body Restoration III", School: "Necromancy", Level: 10, ManaCost: 10, CastTime: 3, Effect: "heal", HealMin: 20, HealMax: 50, StatusType: StatBodyPoint, StatusMsg: "A tremendous wave of life energy courses through {target}, regenerating flesh and bone!"}, {ID: 323, Name: "Spectral Fist", School: "Necromancy", Level: 3, ManaCost: 5, CastTime: 3, Effect: "damage", DmgMin: 4, DmgMax: 14, DmgType: "crushing"},
		{ID: 321, Name: "Poison", School: "Necromancy", Level: 17, ManaCost: 20, CastTime: 3, Effect: "debuff", Ticks: 12, TickSpeed: 10 * time.Second, DmgMin: 3, DmgMax: 8, DmgType: "poison", StatusType: PoisonEffect, StatusMsg: "{target} [feel,feels] a burning sensation as poison takes hold."},
		{ID: 326, Name: "Spectral Shield", School: "Necromancy", Level: 9, ManaCost: 9, CastTime: 3, Effect: "armor", Duration: 45 * time.Minute, MaxDuration: 12 * time.Hour, DefBonus: 20, StatusType: DefensiveBuff, StatusMsg: "A ghostly shield hovers before {target}."},
		{ID: 334, Name: "Invigoration I", School: "Necromancy", Level: 2, ManaCost: 4, CastTime: 3, Effect: "heal", HealMin: 3, HealMax: 10, StatusType: StatFatigue},
		{ID: 335, Name: "Invigoration II", School: "Necromancy", Level: 9, ManaCost: 10, CastTime: 3, Effect: "heal", HealMin: 8, HealMax: 25, StatusType: StatFatigue},
		// Invigoration III isnt here i dont think it exists in the game
		{ID: 336, Name: "Wight Animation", School: "Necromancy", Level: 17, CastTime: 3, Effect: "summon", Component: "wight dust"},
		{ID: 337, Name: "Reconstruction", School: "Necromancy", Level: 4, ManaCost: 4, CastTime: 3, Effect: "heal", HealMin: 5, HealMax: 20, StatusType: StatBodyPoint, StatusMsg: "Dark necromantic energy courses through {target}, restoring decayed flesh and mending fractured bones."},
		{ID: 338, Name: "Unstun", School: "Necromancy", Level: 9, ManaCost: 9, CastTime: 2, Effect: "utility", StatusMsg: "{target} [shake,shakes] off the effects of the stun and [regain,regains] composure."},
		{ID: 339, Name: "Destroy Undead I", School: "Necromancy", Level: 3, ManaCost: 5, CastTime: 3, Effect: "damage", DmgMin: 8, DmgMax: 20, DmgType: "undead"},
		{ID: 340, Name: "Destroy Undead II", School: "Necromancy", Level: 8, ManaCost: 12, CastTime: 3, Effect: "damage", DmgMin: 15, DmgMax: 40, DmgType: "undead"},
		{ID: 341, Name: "Destroy Undead III", School: "Necromancy", Level: 13, ManaCost: 20, CastTime: 3, Effect: "damage", DmgMin: 25, DmgMax: 60, DmgType: "undead"},
		{ID: 343, Name: "Regeneration", School: "Necromancy", Level: 27, ManaCost: 27, CastTime: 3, Effect: "buff", Duration: 5 * time.Second, Ticks: 6, StatusType: RegenerationEffect, StatusMsg: "{target} [begin,begins] to heal rapidly."},
		{ID: 345, Name: "Spectral Sword", School: "Necromancy", Level: 7, ManaCost: 10, CastTime: 3, Effect: "damage", DmgMin: 6, DmgMax: 22, DmgType: "slashing", StatusMsg: "A ghostly sword materializes before {caster} and slashes at {target}."},
		{ID: 347, Name: "Divine Blessing", School: "Necromancy", Level: 10, ManaCost: 12, DefBonus: 3, CastTime: 3, Effect: "buff", Duration: 60 * time.Minute, Family: "weapon_skill", StatusType: WeaponSkillBuff, StatusMsg: "{target} [feel,feels] divinely guided in the art of combat."},
		// TODO: Scale Rorin's Fire damage by religious rank and target alignment.
		// Implement religion-specific spell acquisition and monster-specific immunity.
		{ID: 353, Name: "Summon Spectral Warrior", School: "Necromancy", Level: 32, CastTime: 4, Effect: "summon", Component: "diamond"},
		{ID: 354, Name: "Rorin's Fire", School: "Necromancy", Level: 17, ManaCost: 22, CastTime: 3, Effect: "damage", DmgMin: 15, DmgMax: 40, DmgType: "heat", StatusMsg: "A wave of red and orange flames erupts from {caster}'s hand and encircles {target}, hissing and constricting like a snake!"},
		{ID: 355, Name: "Summon Greater Wight", School: "Necromancy", Level: 17, ManaCost: 35, CastTime: 5, Effect: "summon", Component: "wight dust"},
		// TODO: 305 - Breath of Life (Level 14)

		// TODO: 320 - Contagion (Level 23)
		// TODO: 322 - Symbol of Death (Level 25)
		// TODO: 327 - Improve Constitution
		// TODO: 328 - Improve Agility
		// TODO: 329 - Improve Strength
		// TODO: 330 - Improve Quickness
		// TODO: 331 - Improve Perception
		// TODO: 332 - Improve Empathy
		// TODO: 333 - Improve Willpower

		// TODO: 342 - Staunch Flow
		// TODO: 344 - Disruption
		// TODO: 346 - Malthesia's Life Drain
		// TODO: 348 - Curse
		// TODO: 349 - Warp Mind
		// TODO: 350 - Call of Grave
		// TODO: 351 - Wither Limb (Level 24)
		// TODO: 352 - Raise Undead (Level 23)

		// TODO: 355 - Damnthing's Song (Conflicting ID)
		// TODO: 356 - Bald-Headed Freak
	}
	// General (400-415)
	gen := []SpellDef{
		{ID: 400, Name: "Detect Magic", School: "General", Level: 1, ManaCost: 2, CastTime: 2, Effect: "utility"},
		{ID: 401, Name: "Dispel Lesser Magic", School: "General", Level: 5, ManaCost: 8, CastTime: 3, Effect: "utility"},
		{ID: 403, Name: "Mindlink", School: "General", Level: 9, ManaCost: 12, CastTime: 3, Effect: "buff", Family: "mind", Duration: 90 * time.Minute, MaxDuration: 21 * time.Hour},
		//TODO: implement aura sense
		{ID: 404, Name: "Aura Sense", School: "General", Level: 14, ManaCost: 10, CastTime: 3, Effect: "utility"},
		{ID: 405, Name: "See Hidden", School: "General", Level: 3, ManaCost: 5, CastTime: 3, Effect: "utility"},
		{ID: 406, Name: "Dispel Invisibility", School: "General", Level: 8, ManaCost: 10, CastTime: 3, Effect: "utility"},
		{ID: 407, Name: "Analyze Ore", School: "General", Level: 3, ManaCost: 4, CastTime: 3, Effect: "utility"},
		// TODO: Implement Truename mechanics.
		{ID: 408, Name: "Truename", School: "General", Level: 18, ManaCost: 20, CastTime: 3, Effect: "utility"},
		{ID: 412, Name: "Rite of Preparation", School: "General", Level: 9, CastTime: 3, Effect: "utility"},
		{ID: 303, Name: "Cure Poison", School: "General", Level: 11, ManaCost: 12, CastTime: 3, Effect: "heal", StatusType: RemovePoison, StatusMsg: "A blue light flashes around {target}."},
		{ID: 319, Name: "Cure Disease", School: "General", Level: 12, ManaCost: 16, CastTime: 3, Effect: "heal", StatusType: RemoveDisease, StatusMsg: "A purple light flashes around {target}."},
		// TODO: 404 - Aura Sense (Level 14)
		// TODO: 408 - Truename (Level 18)
		// TODO: 409 - Dispel Greater Magic
		// TODO: 410 - Dispel Player
		// TODO: 411 - Mystic Chant
		// TODO: 412 - Rite of Preparation (Level 9)
		// TODO: 415 - My Happy Spell
	}
	// Druidic (500-538)
	druid := []SpellDef{
		{ID: 500, Name: "Plant Snare", School: "Druidic", Family: "Retrained", Level: 4, ManaCost: 6, CastTime: 3, Effect: "debuff", Duration: 2 * time.Minute, DefBonus: -25, StatusMsg: "Plant tendrils shoot up from the ground and ensnare {target}!", StatusType: RestrainedEffect},
		{ID: 501, Name: "Call Storm", School: "Druidic", Level: 23, ManaCost: 30, CastTime: 5, Effect: "utility"},
		{ID: 502, Name: "Disperse Storm", School: "Druidic", Level: 19, ManaCost: 25, CastTime: 5, Effect: "utility"},
		{ID: 503, Name: "Call Lightning", School: "Druidic", Level: 17, ManaCost: 28, CastTime: 4, Effect: "damage", DmgMin: 20, DmgMax: 50, DmgType: "electric", StatusMsg: "{caster} [beckon,beckons] to the sky. The storm clouds overhead shudder in response, and then a streak of lightning is unleashed from above that strikes {target} down amidst a peal of deafening thunder."},
		{ID: 504, Name: "Call Animal", School: "Druidic", Level: 1, ManaCost: 5, CastTime: 5, Effect: "summon"},
		{ID: 505, Name: "Freedom", School: "Druidic", Level: 9, ManaCost: 12, CastTime: 3, Effect: "utility"},
		{ID: 506, Name: "Resist Weather", School: "Druidic", Level: 3, ManaCost: 6, CastTime: 3, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, Family: "weather", StatusType: ResistWeatherEffect, StatusMsg: "Wind circles {target} in a sudden spiral, carrying the scent of earth and rain before fading into stillness."},
		{ID: 507, Name: "Heat Shield", School: "Druidic", Level: 7, ManaCost: 10, CastTime: 3, Effect: "buff", DefBonus: 50, Duration: 45 * time.Minute, Family: "shield buff", StatusType: ColdResistance, StatusMsg: "A translucent blue sphere surrounds {target}."},
		{ID: 508, Name: "Cold Shield", School: "Druidic", Level: 6, ManaCost: 8, CastTime: 3, Effect: "buff", DefBonus: 50, Duration: 45 * time.Minute, Family: "shield buff", StatusType: HeatResistance, StatusMsg: "A translucent red sphere surrounds {target}."},
		{ID: 509, Name: "Repel Plants", School: "Druidic", Level: 10, ManaCost: 12, CastTime: 3, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, Family: "repel", StatusType: RepelPlantsEffect, StatusMsg: "A faint green aura surrounds {target}."},
		{ID: 510, Name: "Repel Plants and Webs", School: "Druidic", Level: 18, ManaCost: 20, CastTime: 3, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, Family: "repel", StatusType: RepelPlantsAndWebsEffect, StatusMsg: "A shimmering green aura surrounds {target}."},
		{ID: 511, Name: "Carapace", School: "Druidic", Level: 8, ManaCost: 10, CastTime: 3, Effect: "defense", Family: "armor", DefBonus: 20, Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, StatusType: DefensiveBuff, StatusMsg: "A thick, hardened carapace forms over {target}, providing a protective layer of natural armor."},
		{ID: 512, Name: "True Aim", School: "Druidic", Level: 15, ManaCost: 15, CastTime: 3, Effect: "buff", Duration: 10 * time.Second, Family: "weapon_skill", StatusType: MissileSkillBuff, DefBonus: 20, StatusMsg: "{target} [feel,feels] a sudden clarity of vision and precision of aim."},
		{ID: 513, Name: "Agility I", School: "Druidic", Level: 4, ManaCost: 6, CastTime: 3, Effect: "buff", DefBonus: 10, Duration: 30 * time.Minute, MaxDuration: 21 * time.Hour, Family: "agility", StatusType: StatAgility},
		{ID: 514, Name: "Agility II", School: "Druidic", Level: 11, ManaCost: 12, CastTime: 3, Effect: "buff", DefBonus: 20, Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, Family: "agility", StatusType: StatAgility},
		{ID: 515, Name: "Agility III", School: "Druidic", Level: 16, ManaCost: 20, CastTime: 3, Effect: "buff", DefBonus: 30, Duration: 60 * time.Minute, MaxDuration: 21 * time.Hour, Family: "agility", StatusType: StatAgility},
		{ID: 516, Name: "Wall of Thorns", School: "Druidic", Level: 14, ManaCost: 20, CastTime: 3, Effect: "utility", Duration: 2 * time.Minute, DmgMin: 5, DmgMax: 15, DmgType: "piercing", StatusMsg: "{caster} [gesture,gestures], and a wall of thick, thorny vines erupts from the ground!"},
		{ID: 517, Name: "Sticks to Snake", School: "Druidic", Level: 5, ManaCost: 8, CastTime: 5, Effect: "summon", StatusMsg: "{caster} [call,calls] upon the power of nature to transform a stick into a snake!"},
		{ID: 518, Name: "Claw Growth", School: "Druidic", Level: 2, ManaCost: 4, CastTime: 3, Effect: "buff", DefBonus: 4, Duration: 90 * time.Minute, MaxDuration: 21 * time.Hour, Family: "clawgrowth", StatusType: ClawGrowth, StatusMsg: "The claws of the elder wolf manifest upon {target}!"},
		{ID: 519, Name: "Sunray", School: "Druidic", Level: 13, ManaCost: 18, CastTime: 3, Effect: "debuff", DefBonus: -20, Duration: 7 * time.Second, StatusType: StunnedEffect, StatusMsg: "A brilliant ray of golden sunlight bursts forth from {casterPossessive} hand, striking {target} with blinding intensity!"},
		{ID: 520, Name: "Night Vision", School: "Druidic", Level: 1, ManaCost: 2, CastTime: 2, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, Family: "nightvision", StatusType: NightVisionBuff, StatusMsg: "[Your,{caster}'s] eyes adjust to the darkness."},
		{ID: 521, Name: "Camouflage", School: "Druidic", Level: 7, ManaCost: 8, CastTime: 3, Effect: "buff", DefBonus: 10, Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, StatusMsg: "The colors and textures of the surrounding terrain ripple across {target}, blending them into the environment.", StatusType: StealthBuff},
		{ID: 522, Name: "Insect Swarm", School: "Druidic", Level: 25, ManaCost: 30, CastTime: 4, TickSpeed: 10 * time.Second, Effect: "debuff", Duration: 2 * time.Minute, Ticks: 12, DefBonus: -25, DmgMin: 5, DmgMax: 10, Family: "restraint", StatusType: RestrainedEffect, StatusMsg: "A swirling cloud of biting insects engulfs {target}!"},
		{ID: 523, Name: "Earth Spike", School: "Druidic", Level: 5, ManaCost: 7, CastTime: 3, Effect: "damage", DmgMin: 5, DmgMax: 18, DmgType: "crushing", StatusMsg: "{caster} [gesture,gestures], and a jagged spike of earth erupts beneath {target}, impaling them!"},
		{ID: 524, Name: "Earth Wave", School: "Druidic", Level: 12, ManaCost: 16, CastTime: 3, Effect: "debuff", Duration: 7 * time.Second, StatusType: StunnedEffect, DefBonus: -20, StatusMsg: "The ground shakes violently as a wave of earth crashes down on {target}!"},
		{ID: 528, Name: "Free Action", School: "Druidic", Level: 20, ManaCost: 25, CastTime: 3, Effect: "buff", Family: "repel", Duration: 90 * time.Minute, MaxDuration: 21 * time.Hour, StatusType: FreeActionEffect, StatusMsg: "{target} [feel,feels] a newfound freedom of movement."},
		{ID: 531, Name: "Tree Door", School: "Druidic", Level: 10, ManaCost: 15, CastTime: 3, Effect: "utility"},
		{ID: 530, Name: "Spider Climb", School: "Druidic", Level: 8, ManaCost: 10, CastTime: 3, Effect: "buff", Duration: 45 * time.Minute, MaxDuration: 21 * time.Hour, DefBonus: 10, StatusType: ClimbEffect, StatusMsg: "{target} [feel,feels] a newfound affinity for climbing."},
		{ID: 532, Name: "Ride the Lightning", School: "Druidic", Level: 34, ManaCost: 40, CastTime: 4, Effect: "buff", Duration: 45 * time.Minute, StatusType: RideTheLightning, StatusMsg: "A faint aura of crackling electrical energy surrounds {target}."},
		{ID: 533, Name: "Commune with Nature", School: "Druidic", Level: 27, ManaCost: 30, CastTime: 5, Effect: "utility"},
		{ID: 534, Name: "Claws of the Elder Wolf", School: "Druidic", Level: 21, ManaCost: 25, CastTime: 3, Effect: "buff", DefBonus: 8, Duration: 90 * time.Minute, MaxDuration: 21 * time.Hour, Family: "clawgrowth", StatusType: ElderWolfEffect, StatusMsg: "The claws of the elder wolf manifest upon {target}, shimmering with magical energy."},
		{ID: 535, Name: "Form Lock", School: "Druidic", Level: 18, ManaCost: 20, CastTime: 3, Effect: "debuff", DefBonus: 1, Duration: 2 * time.Minute, StatusType: FormLockEffect, StatusMsg: "{target} [feel,feels] magically bound to their current form."},
		// TODO: 525 - Whirlwind
		// TODO: 526 - Creeping Death
		// TODO: 527 - Animal Form
		// TODO: 529 - Ice Storm
		// TODO: 536 - Wolf Form (Level 26)
		// TODO: 537 - Burning Claws
		// TODO: 538 - Scion of Earthsoul
	}

	// ==================================================
	// SPECIAL — Internal attribute improvement spells
	// ==================================================
	// Druidic (500-538)
	special := []SpellDef{
		{ID: 327, Name: "Improve Constitution", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 328, Name: "Improve Agility", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 329, Name: "Improve Strength", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 330, Name: "Improve Quickness", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 331, Name: "Improve Perception", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 332, Name: "Improve Empathy", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
		{ID: 333, Name: "Improve Willpower", School: "SPECIAL", Level: 0, Effect: "improve_stat"},
	}
	spellRegistry = append(spellRegistry, conj...)
	spellRegistry = append(spellRegistry, ench...)
	spellRegistry = append(spellRegistry, necro...)
	spellRegistry = append(spellRegistry, gen...)
	spellRegistry = append(spellRegistry, druid...)
	spellRegistry = append(spellRegistry, special...)
}

// FindSpellByID returns a spell by its numeric ID.
func FindSpellByID(id int) *SpellDef {
	for i := range spellRegistry {
		if spellRegistry[i].ID == id {
			return &spellRegistry[i]
		}
	}
	return nil
}

// FindSpellByName finds a spell by prefix match on name.
func FindSpellByName(input string) *SpellDef {
	input = strings.ToLower(input)
	for i := range spellRegistry {
		if strings.ToLower(spellRegistry[i].Name) == input {
			return &spellRegistry[i]
		}
	}
	var match *SpellDef
	for i := range spellRegistry {
		if strings.HasPrefix(strings.ToLower(spellRegistry[i].Name), input) {
			if match != nil {
				return nil // ambiguous
			}
			match = &spellRegistry[i]
		}
	}
	return match
}

// spellSchoolSkill returns the skill ID for a spell school.
func spellSchoolSkill(school string) int {
	switch school {
	case "Conjuration":
		return 7
	case "Enchantment":
		return 14
	case "Necromancy":
		return 30
	case "General":
		return 23 // Spellcraft
	case "Druidic":
		return 17
	default:
		return 23
	}
}

// doLearn handles the LEARN command — learn a spell from a scroll.
// The scroll's Val3 holds the spell number. The player must have the
// appropriate magic school skill at a sufficient level.
func (e *GameEngine) doLearn(ctx context.Context, player *Player, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Learn from what?"}}
	}
	target := strings.ToLower(strings.Join(args, " "))
	target = strings.TrimPrefix(target, "my ")
	target, ordSkip := parseOrdinal(target)
	skip := ordSkip

	for i, ii := range player.Inventory {
		itemDef := e.items[ii.Archetype]
		if itemDef == nil {
			continue
		}
		if !strings.Contains(strings.ToUpper(itemDef.Type), "SCROLL") {
			continue
		}
		name := e.getItemNounName(itemDef)
		if !matchesTarget(name, target, e.getAdjName(ii.Adj1)) {
			continue
		}
		if skip > 0 {
			skip--
			continue
		}

		spellNum := ii.Val3
		if spellNum == 0 {
			return &CommandResult{Messages: []string{"This scroll holds no magical inscription."}}
		}

		spell := FindSpellByID(spellNum)
		if spell == nil || spell.School == "SPECIAL" {
			return &CommandResult{Messages: []string{"The scroll's magic is beyond comprehension."}}
		}

		// Check if already known
		if player.KnownSpells != nil {
			if _, known := player.KnownSpells[spellNum]; known {
				return &CommandResult{Messages: []string{fmt.Sprintf("You already know %s.", spell.Name)}}
			}
		}

		// Map spell school name to required skill ID
		requiredSkill := schoolSkillID(spell.School)
		if requiredSkill < 0 {
			return &CommandResult{Messages: []string{"You cannot learn spells of that school."}}
		}

		// Player must have the school skill at a level >= spell level
		playerSkillLevel := player.Skills[requiredSkill]
		if playerSkillLevel < spell.Level {
			return &CommandResult{Messages: []string{
				fmt.Sprintf("You need %s rank %d to learn %s (you have rank %d).",
					SkillNames[requiredSkill], spell.Level, spell.Name, playerSkillLevel),
			}}
		}

		// Consume the scroll and add the spell
		fullName := e.formatItemName(itemDef, ii.Adj1, ii.Adj2, ii.Adj3)
		player.Inventory = append(player.Inventory[:i], player.Inventory[i+1:]...)
		if player.KnownSpells == nil {
			player.KnownSpells = make(map[int]bool)
		}
		player.KnownSpells[spellNum] = true

		rtSec := e.SetRoundTime(player, 5)
		e.SavePlayer(ctx, player)

		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("You study %s carefully...", fullName),
				fmt.Sprintf("You learn %s! The scroll crumbles to dust.", spell.Name),
				fmt.Sprintf("[Round: %d sec]", rtSec),
			},
			RoomBroadcast: []string{
				fmt.Sprintf("%s studies a scroll, which crumbles away.", player.FirstName),
			},
		}
	}
	return &CommandResult{Messages: []string{"You don't have that."}}
}

// schoolSkillID returns the skill ID required for a given magic school name.
// Returns -1 if the school is unknown.
func schoolSkillID(school string) int {
	switch strings.ToLower(school) {
	case "conjuration":
		return 7
	case "enchantment":
		return 14
	case "druidic":
		return 17
	case "general":
		return 23 // Spellcraft
	case "necromancy":
		return 30
	default:
		return -1
	}
}

// doPrepareSpell handles PREPARE/INVOKE <spell>.
func (e *GameEngine) doPrepareSpell(player *Player, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Prepare what spell?"}}
	}

	if player.Dead {
		return &CommandResult{Messages: []string{"You can't cast spells while dead."}}
	}

	if player.Unconscious {
		return &CommandResult{Messages: []string{"You can't cast spells while unconscous."}}
	}

	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := int(time.Until(player.RoundTimeExpiry).Seconds()) + 1
		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("[Wait %d seconds...]", remaining),
			},
		}
	}

	// Split:
	// PREPARE <spell> WITH <component>
	withIndex := -1
	for i, arg := range args {
		if strings.EqualFold(arg, "with") {
			withIndex = i
			break
		}
	}

	spellArgs := args
	componentArgs := []string{}

	if withIndex >= 0 {
		spellArgs = args[:withIndex]

		if withIndex+1 < len(args) {
			componentArgs = args[withIndex+1:]
		}
	}

	if len(spellArgs) == 0 {
		return &CommandResult{Messages: []string{"Prepare what spell?"}}
	}

	spellText := strings.Join(spellArgs, " ")

	// Allow both numeric IDs and spell names.
	var spell *SpellDef

	if spellID, err := strconv.Atoi(spellText); err == nil {
		spell = FindSpellByID(spellID)
	} else {
		spell = FindSpellByName(spellText)
	}

	if spell == nil {
		return &CommandResult{Messages: []string{"You don't know that spell."}}
	}

	// SPECIAL spells are restricted to scripts and GMs.
	if spell.School == "SPECIAL" && !player.IsGM {
		return &CommandResult{Messages: []string{"You don't know that spell."}}
	}

	if !player.KnownSpells[spell.ID] && !player.IsGM {
		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("You haven't learned %s.", spell.Name),
			},
		}
	}

	manaCost := e.spellManaCost(player, spell)

	if player.Mana < manaCost {
		return &CommandResult{
			Messages: []string{
				fmt.Sprintf(
					"You don't have enough mana. (%s costs %d, you have %d)",
					spell.Name,
					manaCost,
					player.Mana,
				),
			},
		}
	}

	// ---------------------------------------------------------
	// MATERIAL COMPONENT
	// ---------------------------------------------------------

	componentName := spell.Component
	needsComponent := componentName != ""

	// Aelfen do not need a material component for Summon Familiar.
	if spell.ID == 122 && player.Race == RaceAelfen {
		needsComponent = false
	}

	if needsComponent {
		// No WITH supplied.
		if len(componentArgs) == 0 {
			return &CommandResult{
				Messages: []string{
					fmt.Sprintf(
						"This spell requires a material component: %s",
						componentName,
					),
					fmt.Sprintf(
						`[Use "PREPARE %d WITH %s" to properly invoke this spell]`,
						spell.ID,
						componentName,
					),
				},
			}
		}

		componentTarget := strings.ToLower(strings.Join(componentArgs, " "))
		componentTarget = strings.TrimSpace(componentTarget)
		componentTarget = strings.TrimPrefix(componentTarget, "my ")

		foundIndex := -1
		foundName := ""

		for i, ii := range player.Inventory {
			itemDef := e.items[ii.Archetype]
			if itemDef == nil {
				continue
			}

			fullName := strings.ToLower(
				e.formatItemName(
					itemDef,
					ii.Adj1,
					ii.Adj2,
					ii.Adj3,
				),
			)

			noun := strings.ToLower(e.getItemNounName(itemDef))

			// Strip articles from formatted item name.
			checkName := strings.TrimSpace(fullName)
			checkName = strings.TrimPrefix(checkName, "a ")
			checkName = strings.TrimPrefix(checkName, "an ")
			checkName = strings.TrimPrefix(checkName, "some ")
			checkName = strings.TrimPrefix(checkName, "the ")

			// The required component must actually be present
			// in the item's resolved name.
			required := strings.ToLower(componentName)

			if strings.Contains(checkName, required) ||
				strings.EqualFold(noun, required) {

				// If the player supplied a component name,
				// make sure this particular item matches it too.
				if componentTarget == "" ||
					strings.Contains(checkName, componentTarget) ||
					strings.Contains(componentTarget, checkName) {

					foundIndex = i
					foundName = fullName
					break
				}
			}
		}

		if foundIndex < 0 {
			return &CommandResult{
				Messages: []string{
					fmt.Sprintf(
						"You do not have the required material component: %s.",
						componentName,
					),
				},
			}
		}

		// Consume component AT PREPARE TIME.
		player.Inventory = append(
			player.Inventory[:foundIndex],
			player.Inventory[foundIndex+1:]...,
		)

		// Keep article/capitalization close to original game text.
		foundName = strings.TrimSpace(foundName)

		if len(foundName) > 0 {
			foundName = strings.ToUpper(foundName[:1]) + foundName[1:]
		}

		// Finish preparation below, but remember the component message.
		player.PreparedSpell = spell.ID

		castTime := e.SetRoundTime(player, e.spellCastTime(player, spell))

		return &CommandResult{
			Messages: []string{
				fmt.Sprintf(
					"%s turns to dust as it is absorbed by the magic of your spell!",
					foundName,
				),
				fmt.Sprintf(
					"You prepare the %s spell.",
					spell.Name,
				),
				fmt.Sprintf("[Round: %d sec]", castTime),
			},
			RoomBroadcast: []string{
				fmt.Sprintf("%s prepares a spell.", e.playerDisplayName(player)),
			},
		}
	}

	// ---------------------------------------------------------
	// NORMAL SPELL
	// ---------------------------------------------------------

	player.PreparedSpell = spell.ID
	castTime := e.SetRoundTime(player, e.spellCastTime(player, spell))

	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You prepare the %s spell.", spell.Name),
			fmt.Sprintf("[Round: %d sec]", castTime),
		},
		RoomBroadcast: []string{
			fmt.Sprintf("%s prepares a spell.", e.playerDisplayName(player)),
		},
	}
}

func (e *GameEngine) tryInterruptPlayerSpell(player *Player) bool {
	if player == nil {
		return false
	}

	// No spell is currently prepared.
	if player.PreparedSpell <= 0 {
		return false
	}

	// Wizard's Armor prevents spell disruption.
	if _, ok := player.HasStatEffect(WizardsArmorEffect); ok {
		return false
	}

	// Successful damaging hits have a 50% chance
	// to disrupt the prepared spell.
	if rand.Intn(2) != 0 {
		return false
	}

	player.PreparedSpell = 0

	return true
}

func (e *GameEngine) tryInterruptMonsterSpell(inst *MonsterInstance, def *gameworld.MonsterDef) bool {
	if inst == nil || def == nil {
		return false
	}

	// No spell is currently being prepared.
	if inst.PreparedSpell <= 0 {
		return false
	}

	// NONDISRUPTABLE monsters cannot have their spells disrupted.
	// Wire this in once NONDISRUPTABLE is implemented.
	//
	// if def.NonDisruptable {
	// 	return false
	// }

	// 50% chance to disrupt.
	if rand.Intn(2) != 0 {
		return false
	}

	// Cancel the pending spell completely.
	inst.PreparedSpell = 0
	inst.SpellReadyAt = time.Time{}

	return true
}

// doCastSpell handles CAST [target].
func (e *GameEngine) doCastSpell(ctx context.Context, player *Player, args []string) *CommandResult {
	if player.Dead {
		return &CommandResult{
			Messages: []string{"You can't cast spells while dead."},
		}
	}

	if player.Unconscious {
		return &CommandResult{
			Messages: []string{"You can't cast spells while unconscous."},
		}
	}

	if player.Wielded != nil {
		return &CommandResult{
			Messages: []string{"You'll have to unwield to do that."},
		}
	}

	if _, ok := player.HasStatEffect(SilenceEffect); ok {
		return &CommandResult{
			Messages: []string{"You cannot cast spells while silenced."},
		}
	}

	if player.Offhand != nil {
		offhandDef := e.items[player.Offhand.Archetype]
		if offhandDef == nil || offhandDef.Type != "SHIELD" {
			return &CommandResult{
				Messages: []string{"You'll have to unwield to do that."},
			}
		}
	}

	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := int(time.Until(player.RoundTimeExpiry).Seconds()) + 1
		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("[Wait %d seconds...]", remaining),
			},
		}
	}

	// Once CAST is accepted as an action, invisibility is broken.
	// This happens even if no spell is prepared or the spell later fails.
	var revealMsg string
	if e.breakInvisibility(player) {
		revealMsg = "You suddenly fade into view."
	}

	// Helper so every early return after this point preserves
	// the invisibility reveal message.
	withReveal := func(messages []string) []string {
		if revealMsg == "" {
			return messages
		}

		return append(
			[]string{revealMsg},
			messages...,
		)
	}

	// If no spell is prepared, try to prepare+cast in one step.
	if player.PreparedSpell == 0 {
		if len(args) == 0 {
			return &CommandResult{
				Messages: withReveal([]string{
					"You have no spell prepared. Use PREPARE <spell> first.",
				}),
			}
		}

		// Try direct cast: "cast flame bolt <target>"
		spellName := strings.Join(args, " ")
		spell := FindSpellByName(spellName)

		if spell == nil || (spell.School == "SPECIAL" && !player.IsGM) {
			return &CommandResult{
				Messages: withReveal([]string{
					fmt.Sprintf(
						"You don't know a spell called '%s'.",
						spellName,
					),
				}),
			}
		}

		if !player.KnownSpells[spell.ID] && !player.IsGM {
			return &CommandResult{
				Messages: withReveal([]string{
					fmt.Sprintf(
						"You haven't learned %s.",
						spell.Name,
					),
				}),
			}
		}

		player.PreparedSpell = spell.ID
	}

	spell := FindSpellByID(player.PreparedSpell)
	if spell == nil || (spell.School == "SPECIAL" && !player.IsGM) {
		player.PreparedSpell = 0

		return &CommandResult{
			Messages: withReveal([]string{
				"Your spell fizzles.",
			}),
		}
	}

	// Allow inventory item scripts to intercept CAST.
	if len(args) > 0 {
		target := strings.ToLower(strings.Join(args, " "))
		target, skip := parseOrdinal(target)

		room := e.rooms[player.RoomNumber]

		for i := range player.Inventory {
			ii := &player.Inventory[i]

			itemDef := e.items[ii.Archetype]
			if itemDef == nil {
				continue
			}

			name := e.getItemNounName(itemDef)

			matched :=
				matchesTarget(name, target, e.getAdjName(ii.Adj1)) ||
					matchesTarget(name, target, e.getAdjName(ii.Adj2)) ||
					matchesTarget(name, target, e.getAdjName(ii.Adj3))

			if !matched {
				continue
			}

			if skip > 0 {
				skip--
				continue
			}

			tempRI := gameworld.RoomItem{
				Ref:       -1,
				Archetype: ii.Archetype,
				Adj1:      ii.Adj1,
				Adj2:      ii.Adj2,
				Adj3:      ii.Adj3,
				Val1:      ii.Val1,
				Val2:      ii.Val2,
				Val3:      ii.Val3,
				Val4:      ii.Val4,
				Val5:      ii.Val5,
			}

			preSC := e.RunPreverbScripts(
				player,
				room,
				"CAST",
				&tempRI,
				itemDef,
			)

			// Persist changes made by the item script.
			ii.Val1 = tempRI.Val1
			ii.Val2 = tempRI.Val2
			ii.Val3 = tempRI.Val3
			ii.Val4 = tempRI.Val4
			ii.Val5 = tempRI.Val5

			// Script completely handled CAST.
			if preSC.Blocked {
				e.SavePlayer(ctx, player)

				return &CommandResult{
					Messages:      withReveal(preSC.Messages),
					RoomBroadcast: preSC.RoomMsgs,
					GMBroadcast:   preSC.GMMsgs,
					PlayerState:   player,
				}
			}

			break
		}
	}

	// Mana cost = spell level (from LEGENDS.DOC)
	// Base mana cost is the spell's level.
	// Spell mastery reduces the cost by 2 per rank,
	// to a minimum of half the original cost, rounded down.
	manaCost := e.spellManaCost(player, spell)

	if player.Mana < manaCost {
		player.PreparedSpell = 0

		return &CommandResult{
			Messages: withReveal([]string{
				fmt.Sprintf(
					"Not enough mana! (%s requires %d, you have %d)",
					spell.Name,
					manaCost,
					player.Mana,
				),
			}),
		}
	}

	// Check roundtime.
	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := time.Until(player.RoundTimeExpiry).Seconds()

		return &CommandResult{
			Messages: withReveal([]string{
				fmt.Sprintf(
					"You are still preparing... %.0f seconds remaining.",
					remaining+0.5,
				),
			}),
		}
	}

	// Deduct mana and consume the prepared spell.
	player.Mana -= manaCost
	player.PreparedSpell = 0

	// Spellcraft skill check.
	spellcraftSkill := player.Skills[23]
	castChance := 25 +
		player.EffectiveStat(StatEmpathy)/10 +
		spellcraftSkill*5

	if castChance > 95 {
		castChance = 95
	}

	if player.IsGM {
		castChance = 100
	}

	castRoll := rand.Intn(100) + 1

	// Extreme failure.
	if castRoll == 100 && !player.IsGM {
		rtSec := e.SetRoundTime(player, 3)

		return &CommandResult{
			Messages: withReveal([]string{
				fmt.Sprintf(
					"[Success: %d%%, Roll %d] Extreme failure! The spell backfires!",
					castChance,
					castRoll,
				),
				fmt.Sprintf("[Round: %d sec]", rtSec),
			}),
			RoomBroadcast: []string{
				fmt.Sprintf(
					"Magic begins to form around %s but then fizzles.",
					e.playerDisplayName(player),
				),
			},
		}
	}
	spectacularSuccess := castRoll == 1

	// Normal failure. No additional roundtime.
	if castRoll > castChance && !player.IsGM {
		return &CommandResult{
			Messages: withReveal([]string{
				fmt.Sprintf(
					"[Success: %d%%, Roll %d] Failure.",
					castChance,
					castRoll,
				),
			}),
			RoomBroadcast: []string{
				fmt.Sprintf(
					"Magic begins to form around %s but then fizzles.",
					e.playerDisplayName(player),
				),
			},
		}
	}

	// Show success roll to caster.
	successMsg := fmt.Sprintf(
		"[Success: %d%%, Roll %d] Success!",
		castChance,
		castRoll,
	)

	if spectacularSuccess {
		successMsg = fmt.Sprintf(
			"[Success: %d%%, Roll %d] Spectacular success!",
			castChance,
			castRoll,
		)
	}

	result := &CommandResult{}

	switch spell.Effect {

	case "enchant":
		return e.castEnchant(player, spell, args, true)

	case "damage":
		if spell.MaxTargets > 1 {
			result = e.castMultiTargetDamageSpell(
				player,
				spell,
				args,
				spectacularSuccess,
			)
		} else {
			result = e.castDamageSpell(
				player,
				spell,
				args,
				spectacularSuccess,
			)
		}

	case "heal":
		result = e.castHealSpell(
			player,
			spell,
			args,
			true,
		)

	case "defense":
		result = e.castStatusSpell(
			player,
			spell,
			args,
			true,
		)

	case "buff":
		result = e.castStatusSpell(
			player,
			spell,
			args,
			true,
		)

	case "summon":
		result = e.castSummonSpell(
			player,
			spell,
			args,
		)

	case "debuff":
		result = e.castDebuff(
			player,
			spell,
			args,
			true,
		)

	case "utility":
		result = e.castUtilitySpell(
			ctx,
			player,
			spell,
			args,
		)

	case "improve_stat":
		if player == nil {
			break
		}

		msg := e.improveStat(player, spell.ID)
		if msg != "" {
			result.Messages = append(result.Messages, msg)
		}
	default:
		result.Messages = []string{
			fmt.Sprintf(
				"You gesture and cast %s.",
				spell.Name,
			),
		}

		result.RoomBroadcast = []string{
			fmt.Sprintf(
				"%s gestures and casts %s.",
				e.playerDisplayName(player),
				spell.Name,
			),
		}
	}

	// Prepend success roll.
	result.Messages = append(
		[]string{successMsg},
		result.Messages...,
	)

	// If casting broke invisibility, that message comes first.
	result.Messages = withReveal(result.Messages)

	//e.SetRoundTime(player, e.spellCastTime(player, spell))

	e.SavePlayer(ctx, player)

	return result
}

func (e *GameEngine) castMultiTargetDamageSpell(player *Player, spell *SpellDef, args []string, spectacular bool) *CommandResult {

	if e.monsterMgr == nil {
		return e.castDamageSpell(player, spell, args, spectacular)
	}

	selectedTargets := e.getValidTargets(player)

	// Resolve the primary target.
	primaryID := -1

	if len(args) > 0 {
		inst, _ := e.findMonsterInRoom(
			player, strings.Join(args, " "),
		)

		if inst != nil {
			primaryID = inst.ID
		}

	} else if player.CombatTarget != nil &&
		player.CombatTarget.IsMonster {

		primaryID = player.CombatTarget.MonsterID
	}

	if primaryID == -1 {
		return e.castDamageSpell(player, spell, args, spectacular)
	}

	// Validate the primary target.
	primaryFound := false

	for _, inst := range e.monsterMgr.MonstersInRoom(player.RoomNumber) {

		if inst.ID == primaryID &&
			inst.Alive &&
			!inst.HasStatEffect(InvisibilityEffect) {

			primaryFound = true
			break
		}
	}

	if !primaryFound {
		return e.castDamageSpell(player, spell, args, spectacular)
	}

	// Fire at the primary target.
	result := e.castDamageSpell(
		player, spell, args, spectacular, primaryID,
	)

	targetsHit := 1

	// Fire at additional selected targets.
	for _, id := range selectedTargets {

		if targetsHit >= spell.MaxTargets {
			break
		}

		// Never hit the primary target twice.
		if id == primaryID {
			continue
		}

		hit := e.castDamageSpell(
			player, spell, nil, spectacular, id,
		)

		result.Messages = append(
			result.Messages, hit.Messages...,
		)

		result.RoomBroadcast = append(
			result.RoomBroadcast, hit.RoomBroadcast...,
		)

		targetsHit++
	}

	return result
}

func (e *GameEngine) castMysticKey(player *Player, args []string) *CommandResult {

	if len(args) == 0 {
		return &CommandResult{
			Messages: []string{"Cast Mystic Key on what?"},
		}
	}

	// Allow:
	// CAST CHEST
	// CAST ON CHEST
	if strings.EqualFold(args[0], "on") {
		args = args[1:]
	}

	if len(args) == 0 {
		return &CommandResult{
			Messages: []string{"Cast Mystic Key on what?"},
		}
	}

	targetName := strings.ToLower(strings.Join(args, " "))
	targetName = strings.TrimPrefix(targetName, "my ")

	targetName, targetSkip := parseOrdinal(targetName)

	room := e.rooms[player.RoomNumber]
	if room == nil {
		return &CommandResult{
			Messages: []string{"You can't do that here."},
		}
	}

	var inventoryTarget *InventoryItem
	var roomTarget *gameworld.RoomItem
	var targetDef *gameworld.ItemDef

	// ------------------------------------------------------------
	// Search carried containers first.
	// ------------------------------------------------------------

	skip := targetSkip

	for i := range player.Inventory {
		ii := &player.Inventory[i]

		def := e.items[ii.Archetype]
		if def == nil {
			continue
		}

		if def.Container == "" {
			continue
		}

		noun := e.getItemNounName(def)

		matched :=
			matchesTarget(
				noun,
				targetName,
				e.getAdjName(ii.Adj1),
			) ||
				matchesTarget(
					noun,
					targetName,
					e.getAdjName(ii.Adj2),
				) ||
				matchesTarget(
					noun,
					targetName,
					e.getAdjName(ii.Adj3),
				)

		if !matched {
			continue
		}

		if skip > 0 {
			skip--
			continue
		}

		inventoryTarget = ii
		targetDef = def
		break
	}

	// ------------------------------------------------------------
	// If not carried, search room containers.
	// ------------------------------------------------------------

	if inventoryTarget == nil {
		skip = targetSkip

		for i := range room.Items {
			ri := &room.Items[i]

			if ri.IsPut {
				continue
			}

			def := e.items[ri.Archetype]
			if def == nil {
				continue
			}

			if !containsFlag(def.Flags, "LOCKABLE") {
				continue
			}

			noun := e.getItemNounName(def)

			matched :=
				matchesTarget(
					noun,
					targetName,
					e.getAdjName(ri.Adj1),
				) ||
					matchesTarget(
						noun,
						targetName,
						e.getAdjName(ri.Adj2),
					) ||
					matchesTarget(
						noun,
						targetName,
						e.getAdjName(ri.Adj3),
					)

			if !matched {
				continue
			}

			if skip > 0 {
				skip--
				continue
			}

			roomTarget = ri
			targetDef = def
			break
		}
	}

	if inventoryTarget == nil && roomTarget == nil {
		return &CommandResult{
			Messages: []string{"You don't see that here."},
		}
	}

	if targetDef == nil || !containsFlag(targetDef.Flags, "LOCKABLE") {
		return &CommandResult{
			Messages: []string{"That doesn't have a lock."},
		}
	}

	// ------------------------------------------------------------
	// Get current state and lock difficulty.
	// ------------------------------------------------------------

	state := ""
	lockDifficulty := 0

	if inventoryTarget != nil {
		state = inventoryTarget.State
		lockDifficulty = inventoryTarget.Val1
	} else {
		state = roomTarget.State
		lockDifficulty = roomTarget.Val1
	}

	if !strings.EqualFold(state, "LOCKED") {
		return &CommandResult{
			Messages: []string{"It isn't locked."},
		}
	}

	// ------------------------------------------------------------
	// Mystic Key acts as exactly 7 ranks of Lockpicking.
	//
	// Same formula as PICK:
	//
	// 30
	// + (ranks - 1) * 5
	// + PER / 10
	// - lock difficulty
	// ------------------------------------------------------------

	const mysticKeyRanks = 7

	chance := 30 +
		(mysticKeyRanks-1)*5 +
		player.Perception/10 -
		lockDifficulty

	if chance < 1 {
		chance = 1
	}

	if chance > 95 {
		chance = 95
	}

	roll := rand.Intn(100) + 1

	// ------------------------------------------------------------
	// Display name.
	// ------------------------------------------------------------

	var displayName string

	if inventoryTarget != nil {
		displayName = e.formatItemName(
			targetDef,
			inventoryTarget.Adj1,
			inventoryTarget.Adj2,
			inventoryTarget.Adj3,
		)
	} else {
		displayName = e.formatItemName(
			targetDef,
			roomTarget.Adj1,
			roomTarget.Adj2,
			roomTarget.Adj3,
		)
	}

	result := &CommandResult{}

	// ------------------------------------------------------------
	// SUCCESS
	// ------------------------------------------------------------

	if roll <= chance {
		if inventoryTarget != nil {
			inventoryTarget.State = "CLOSED"
		} else {
			roomTarget.State = "CLOSED"
		}

		// Legacy Mystic Key does NOT show another success roll.
		result.Messages = []string{
			fmt.Sprintf(
				"You hear a click from within %s.",
				displayName,
			),
		}

		result.RoomBroadcast = []string{
			fmt.Sprintf(
				"%s gestures toward %s.",
				e.playerDisplayName(player),
				displayName,
			),
		}

		return result
	}

	// ------------------------------------------------------------
	// FAILURE
	//
	// Spell itself succeeded, but the magical lockpick attempt
	// failed. Legacy behavior does not expose this hidden roll.
	// ------------------------------------------------------------

	result.Messages = []string{
		fmt.Sprintf(
			"%s shudders for a moment.",
			capArticle(displayName),
		),
	}

	result.RoomBroadcast = []string{
		fmt.Sprintf(
			"%s gestures toward %s.",
			e.playerDisplayName(player),
			displayName,
		),
	}

	return result
}

func (e *GameEngine) castSummonSpell(player *Player, spell *SpellDef, args []string) *CommandResult {

	if e.playerHasSummon(player) {
		return &CommandResult{
			Messages: []string{
				"You already have a summoned creature under your control.",
			},
		}
	}

	switch spell.ID {
	case 122, 504: // Summon Familiar and druid call animal
		familiarPool := []int{58, 9, 10, 11, 8, 7}
		monsterNum := familiarPool[rand.Intn(len(familiarPool))]
		return e.summonCreature(player, monsterNum)
	case 517: // Stick to snake  -- summon viper
		return e.summonCreature(player, 15)
	case 106: // Summon Fire Elemental
		return e.summonCreature(player, 5)
	case 107: // Summon Air Elemental
		return e.summonCreature(player, 3)

	case 108: // Summon Water Elemental
		return e.summonCreature(player, 6)

	case 123: // Summon Earth Elemental
		return e.summonCreature(player, 4)

	case 109: // Summon Gargoyle
		return e.summonCreature(player, 0)

	case 355: // Summon Greater Wight
		return e.summonCreature(player, 53)
	case 306, 307: // Animate Skeleton / Animate Zombie
		for _, corpse := range e.monsterMgr.AllMonstersInRoom(player.RoomNumber) {
			if corpse.Alive {
				continue
			}

			def := e.monsters[corpse.DefNumber]
			if def == nil || def.Discorporate || def.BodyType != "HUMAN" {
				continue
			}

			e.monsterMgr.RemoveMonster(corpse.ID)

			// Darken the caster's aura.
			player.Alignment -= spell.Level

			if spell.ID == 306 {
				return e.summonCreature(player, 1)
			}

			return e.summonCreature(player, 2)
		}

		return &CommandResult{
			Messages: []string{"There is no suitable corpse here."},
		}
	case 336: // Wight Animation
		if player.Alignment > -100 {
			return &CommandResult{
				Messages: []string{
					"Your aura is not dark enough to summon a greater wight.",
				},
			}
		}

		return e.summonCreature(player, 53)
	case 353: // Summon Spectral Warrior
		if player.Alignment < 100 {
			return &CommandResult{
				Messages: []string{
					"Your aura is not pure enough to summon a spectral warrior.",
				},
			}
		}

		return e.summonCreature(player, 130)

	default:
		return &CommandResult{
			Messages: []string{"Nothing answers your summons."},
		}
	}
}

func (e *GameEngine) castDebuff(player *Player, spell *SpellDef, args []string, showCastMessage bool) *CommandResult {

	if len(args) == 0 {
		return &CommandResult{
			Messages: []string{"Cast at what?"},
		}
	}

	targetName := strings.Join(args, " ")
	casterName := e.playerDisplayName(player)

	// ---------------------------------------------------------
	// MONSTER TARGET
	// ---------------------------------------------------------

	inst, def := e.findMonsterInRoom(player, targetName)

	if inst != nil {

		name := FormatMonsterName(def, e.monAdjs)
		article := articleFor(name, def.Unique)
		displayName := article + name

		duration := e.spellDuration(player, spell, spell.Duration)

		if spell.TickSpeed > 0 {
			duration = spell.TickSpeed
		}

		// Determine which monster immunity applies.
		switch spell.StatusType {

		case RestrainedEffect:
			if repelsRestraint(spell.ID, inst.HasStatEffect) {
				duration = 0
			} else {
				duration = durationByImmunity(
					duration,
					monsterImmunity(def, gameworld.ImmunityEnsnare),
				)
			}

		case FearEffect, SleepEffect:
			duration = durationByImmunity(
				duration,
				monsterImmunity(def, gameworld.ImmunityNervousSystem),
			)

		case SilenceEffect:
			if def.SilenceIgnore {
				duration = 0
			}
		}

		// Immune to the effect.
		if duration <= 0 {
			return &CommandResult{
				Messages: []string{
					fmt.Sprintf(
						"%s%s is unaffected.",
						capArticle(article),
						name,
					),
				},
			}
		}

		// Slumber spells are limited by monster base XP.
		if spell.StatusType == SleepEffect {

			maxXP := 0

			switch spell.ID {
			case 216: // Slumber I
				maxXP = 150

			case 217: // Slumber II
				maxXP = 400

			case 218: // Slumber III
				maxXP = 0 // Unlimited
			}

			if maxXP > 0 && monsterBaseXP(def) > maxXP {
				return &CommandResult{
					Messages: []string{
						fmt.Sprintf(
							"%s%s is unaffected.",
							capArticle(article),
							name,
						),
					},
				}
			}
		}

		if spell.StatusType == RestrainedEffect &&
			inst.HasStatEffect(RestrainedEffect) {

			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}

		// Apply the status.
		e.applyMonsterStatEffect(
			inst.ID,
			spell.ID,
			EffectSourceSpell,
			spell.StatusType,
			spell.DefBonus,
			duration,
			spell.Ticks,
		)

		result := &CommandResult{}

		// Casting announcement.
		if showCastMessage {

			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"You gesture at %s and cast %s.",
					displayName,
					spell.Name,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures at %s and casts %s.",
					casterName,
					displayName,
					spell.Name,
				),
			)
		}

		// Spell-specific status messages.
		if spell.StatusMsg != "" {

			result.Messages = append(
				result.Messages,
				formatStatusMsg(
					spell.StatusMsg,
					"You",
					displayName,
					true,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					displayName,
					false,
				),
			)
		}

		// -----------------------------------------------------
		// EARTH WAVE
		// Stuns through the normal status effect and also
		// knocks the monster to the ground.
		// -----------------------------------------------------

		if spell.ID == 524 {

			if e.knockDownMonster(inst.ID) {

				msg := fmt.Sprintf(
					"%s%s is knocked to the ground!",
					capArticle(article),
					name,
				)

				result.Messages = append(
					result.Messages,
					msg,
				)

				result.RoomBroadcast = append(
					result.RoomBroadcast,
					msg,
				)
			}
		}

		// Fear causes an immediate flee.
		if spell.StatusType == FearEffect {

			e.monsterFlee(inst, def)

			if player.CombatTarget != nil &&
				player.CombatTarget.IsMonster &&
				player.CombatTarget.MonsterID == inst.ID {

				player.CombatTarget = nil
				player.Joined = false
			}
		}

		return result
	}

	// ---------------------------------------------------------
	// PLAYER TARGET
	// ---------------------------------------------------------

	var target *Player

	switch {
	case strings.EqualFold(targetName, "self"),
		strings.EqualFold(targetName, "me"),
		strings.EqualFold(targetName, "myself"),
		strings.EqualFold(targetName, player.FirstName):

		target = player

	default:
		target = e.findPlayerInRoom(player, targetName)
	}

	if target != nil {

		if spell.StatusType == RestrainedEffect &&
			repelsRestraint(spell.ID, func(stat StatID) bool {
				_, ok := target.HasStatEffect(stat)
				return ok
			}) {

			msg := fmt.Sprintf(
				"%s is unaffected.",
				e.playerDisplayName(target),
			)

			if target == player {
				msg = "You are unaffected."
			}

			return &CommandResult{
				Messages: []string{msg},
			}
		}

		if spell.StatusType == RestrainedEffect {
			if _, ok := target.HasStatEffect(RestrainedEffect); ok {
				return &CommandResult{
					Messages: []string{"Nothing happens."},
				}
			}
		}

		duration := e.spellDuration(player, spell, spell.Duration)

		if spell.TickSpeed > 0 {
			duration = spell.TickSpeed
		}

		target.ApplyStatEffect(
			spell.ID,
			EffectSourceSpell,
			spell.StatusType,
			spell.DefBonus,
			duration,
			spell.Ticks,
			spell.MaxDuration,
		)

		result := &CommandResult{}

		targetDisplayName := e.playerDisplayName(target)

		// The caster sees "you" when targeting themselves.
		playerTargetName := targetDisplayName

		if target == player {
			playerTargetName = "you"
		}

		// Casting announcement.
		if showCastMessage {

			castTargetName := targetDisplayName

			if target == player {
				castTargetName = "yourself"
			}

			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"You gesture at %s and cast %s.",
					castTargetName,
					spell.Name,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures at %s and casts %s.",
					casterName,
					targetDisplayName,
					spell.Name,
				),
			)
		}

		// Spell-specific status messages.
		if spell.StatusMsg != "" {

			result.Messages = append(
				result.Messages,
				formatStatusMsg(
					spell.StatusMsg,
					"You",
					playerTargetName,
					true,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					targetDisplayName,
					false,
				),
			)
		}

		// -----------------------------------------------------
		// EARTH WAVE
		// Knock the player down unless already prone or flying.
		// -----------------------------------------------------

		if spell.ID == 524 &&
			target.Position != 2 &&
			target.Position != 4 {

			target.Position = 2

			msg := fmt.Sprintf(
				"%s is knocked to the ground!",
				targetDisplayName,
			)

			if target == player {

				result.Messages = append(
					result.Messages,
					"You are knocked to the ground!",
				)

			} else {

				result.Messages = append(
					result.Messages,
					msg,
				)

				if e.sendToPlayer != nil {
					e.sendToPlayer(
						target.FirstName,
						[]string{
							"You are knocked to the ground!",
						},
					)
				}
			}

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				msg,
			)
		}

		return result
	}

	return &CommandResult{
		Messages: []string{"You don't see that here."},
	}
}

func repelsRestraint(spellID int, hasEffect func(StatID) bool) bool {
	switch spellID {
	case 500: // Plant Snare
		return hasEffect(RepelPlantsEffect) ||
			hasEffect(RepelPlantsAndWebsEffect)

	case 127: // Web
		return hasEffect(RepelPlantsAndWebsEffect)
	}

	return false
}

func (e *GameEngine) knockDownMonster(monsterID int) bool {
	if e.monsterMgr == nil {
		return false
	}

	e.monsterMgr.mu.Lock()
	defer e.monsterMgr.mu.Unlock()

	for i := range e.monsterMgr.instances {
		inst := &e.monsterMgr.instances[i]

		if inst.ID != monsterID || !inst.Alive {
			continue
		}

		// Already prone or flying.
		if inst.Position == 2 || inst.Position == 4 {
			return false
		}

		inst.Position = 2
		return true
	}

	return false
}

func (e *GameEngine) castEnchant(player *Player, spell *SpellDef, args []string, showCastMessage bool) *CommandResult {

	if len(args) == 0 {
		return &CommandResult{
			Messages: []string{"Cast at what?"},
		}
	}

	// ---------------------------------------------------------
	// FIND TARGET ITEM
	// ---------------------------------------------------------

	target := strings.ToLower(strings.Join(args, " "))
	target = strings.TrimPrefix(target, "on ")
	target = strings.TrimPrefix(target, "my ")
	target, skip := parseOrdinal(target)

	var item *InventoryItem

	matches := func(ii *InventoryItem) bool {
		if ii == nil {
			return false
		}

		def := e.items[ii.Archetype]
		if def == nil {
			return false
		}

		name := e.getItemNounName(def)

		if !matchesTarget(name, target, e.getAdjName(ii.Adj1)) &&
			!matchesTarget(name, target, e.getAdjName(ii.Adj2)) &&
			!matchesTarget(name, target, e.getAdjName(ii.Adj3)) {
			return false
		}

		if skip > 0 {
			skip--
			return false
		}

		return true
	}

	// Check wielded weapon.
	if matches(player.Wielded) {
		item = player.Wielded
	}

	// Check inventory.
	if item == nil {
		for i := range player.Inventory {
			if matches(&player.Inventory[i]) {
				item = &player.Inventory[i]
				break
			}
		}
	}

	// Check offhand equipment.
	if item == nil && matches(player.Offhand) {
		item = player.Offhand
	}

	// Check worn equipment.
	if item == nil {
		for i := range player.Worn {
			if matches(&player.Worn[i]) {
				item = &player.Worn[i]
				break
			}
		}
	}

	if item == nil {
		return &CommandResult{
			Messages: []string{"You don't see that here."},
		}
	}

	def := e.items[item.Archetype]

	// ---------------------------------------------------------
	// VALIDATE ITEM TYPE AND SELECT TRAIT
	// ---------------------------------------------------------

	traitName := strings.ToUpper(spell.Trait)

	isEnchantment := strings.HasPrefix(
		traitName,
		"ENCHANTMENT_",
	)

	switch def.Type {

	case "SLASH_WEAPON",
		"PUNCTURE_WEAPON",
		"TWOHAND_WEAPON",
		"POLE_WEAPON",
		"STABTHROWN",
		"POLETHROWN",
		"DRAKIN_SLASH",
		"DRAKIN_POLE",
		"CRUSH_WEAPON",
		"DRAKIN_CRUSH",
		"BOW_WEAPON":

		if isEnchantment {
			traitName += "_WEAPON"
		}

	case "ARMOR", "SHIELD", "HELM":

		if !isEnchantment {
			return &CommandResult{
				Messages: []string{
					"That is not a suitable weapon.",
				},
			}
		}

		traitName += "_ARMOR"

	default:

		msg := "That is not a suitable weapon."

		if isEnchantment {
			msg = "That is not a suitable item."
		}

		return &CommandResult{
			Messages: []string{msg},
		}
	}

	if traitName == "" || e.traits[traitName] == nil {
		return &CommandResult{
			Messages: []string{"Nothing happens."},
		}
	}

	// ---------------------------------------------------------
	// REMOVE EXPIRED TRAITS
	// ---------------------------------------------------------

	e.expireItemTraits(
		&item.Traits,
		&item.TraitExpirations,
		&item.Adj1,
		&item.Adj2,
		&item.Adj3,
	)

	itemName := e.formatItemName(
		def,
		item.Adj1,
		item.Adj2,
		item.Adj3,
	)

	// ---------------------------------------------------------
	// FIND REPLACEABLE ENCHANTMENTS
	// ---------------------------------------------------------

	replaceable := make(map[string]bool)

	replaceable[traitName] = true

	if spell.Family != "" {
		for _, other := range spellRegistry {

			if other.Effect != "enchant" ||
				other.Family != spell.Family ||
				other.Trait == "" {
				continue
			}

			otherTrait := strings.ToUpper(other.Trait)

			if strings.HasPrefix(otherTrait, "ENCHANTMENT_") {

				replaceable[otherTrait+"_WEAPON"] = true
				replaceable[otherTrait+"_ARMOR"] = true

			} else {

				replaceable[otherTrait] = true
			}
		}
	}

	// ---------------------------------------------------------
	// CHECK EXISTING MAGIC
	// ---------------------------------------------------------

	if spell.Family == "enchant" {

		// Check magical properties inherent to the item.
		if e.itemMagicPower(def, nil) > 0 {
			return &CommandResult{
				Messages: []string{
					"That item already has magical properties.",
				},
			}
		}

		// Check instance traits, ignoring enchantments
		// that this spell will replace.
		var remainingTraits []string

		for _, name := range item.Traits {
			if !replaceable[strings.ToUpper(name)] {
				remainingTraits = append(remainingTraits, name)
			}
		}

		tempRI := gameworld.RoomItem{
			Traits: remainingTraits,
		}

		if e.itemMagicPower(nil, &tempRI) > 0 {
			return &CommandResult{
				Messages: []string{
					"That item already has magical properties.",
				},
			}
		}
	}

	// ---------------------------------------------------------
	// REMOVE PREVIOUS ENCHANTMENTS
	// ---------------------------------------------------------

	for name := range replaceable {
		e.removeItemTrait(
			&item.Traits,
			&item.TraitExpirations,
			name,
			&item.Adj1,
			&item.Adj2,
			&item.Adj3,
		)
	}

	// ---------------------------------------------------------
	// APPLY NEW ENCHANTMENT
	// ---------------------------------------------------------

	duration := time.Duration(0)

	if spell.Duration > 0 {
		duration = e.spellDuration(
			player,
			spell,
			spell.Duration,
		)
	}

	e.addItemTrait(
		&item.Traits,
		&item.TraitExpirations,
		traitName,
		duration,
	)

	item.Identified = true

	adj := e.traitAdjective(traitName)
	if adj > 0 {
		addItemAdjective(item, adj)
	}

	// ---------------------------------------------------------
	// BUILD MESSAGES
	// ---------------------------------------------------------

	result := &CommandResult{}

	if showCastMessage {
		result.Messages = append(
			result.Messages,
			fmt.Sprintf("You gesture at %s.", itemName),
		)

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			fmt.Sprintf(
				"%s gestures at %s.",
				e.playerDisplayName(player),
				itemName,
			),
		)
	}

	if spell.StatusMsg != "" {
		msg := strings.ReplaceAll(
			spell.StatusMsg,
			"%s",
			itemName,
		)

		result.Messages = append(result.Messages, msg)
		result.RoomBroadcast = append(result.RoomBroadcast, msg)
	}

	return result
}

var statusVerbPattern = regexp.MustCompile(`\[([^,\[\]]+),([^,\[\]]+)\]`)

func formatStatusMsg(msg, caster, target string, playerView bool) string {
	// Select the correct grammatical form.
	msg = statusVerbPattern.ReplaceAllStringFunc(msg, func(match string) string {
		parts := strings.SplitN(match[1:len(match)-1], ",", 2)

		if playerView {
			return strings.TrimSpace(parts[0])
		}

		return strings.TrimSpace(parts[1])
	})

	// Determine the caster's possessive form.
	casterPossessive := caster + "'s"

	if strings.EqualFold(caster, "you") {
		casterPossessive = "your"
	}

	msg = strings.NewReplacer(
		"{caster}", caster,
		"{casterPossessive}", casterPossessive,
		"{target}", target,
	).Replace(msg)

	// Capitalize the first character.
	if len(msg) > 0 {
		msg = strings.ToUpper(msg[:1]) + msg[1:]
	}

	return msg
}

func (e *GameEngine) spellDuration(player *Player, spell *SpellDef, baseDuration time.Duration) time.Duration {
	if player == nil || spell == nil || baseDuration <= 0 {
		return baseDuration
	}

	rank := e.effectiveSpellMastery(player, spell)
	if rank <= 0 {
		return baseDuration
	}

	// Each rank of mastery increases duration by 10% of
	// the spell's base duration.
	bonus := (baseDuration * time.Duration(rank)) / 10

	return baseDuration + bonus
}

func monsterImmunity(def *gameworld.MonsterDef, immunityType int) int {
	if level, ok := def.Immunities[immunityType]; ok {
		return level
	}

	return 2
}

func (e *GameEngine) summonCreature(player *Player, monsterNum int) *CommandResult {

	def := e.monsters[monsterNum]
	if def == nil || e.monsterMgr == nil {
		return &CommandResult{
			Messages: []string{"Nothing answers your summons."},
		}
	}

	inst := e.monsterMgr.SpawnOne(
		monsterNum,
		player.RoomNumber,
		def.Body+def.ExtraBody,
		def.Mana,
	)

	if inst == nil {
		return &CommandResult{
			Messages: []string{"Your summoning fails."},
		}
	}

	inst.CommanderID = player.FirstName
	inst.ControlType = "SUMMONED"

	displayName := FormatMonsterName(def, e.monAdjs)

	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("A %s appears before you.", capArticle(displayName)),
		},
		RoomBroadcast: []string{
			fmt.Sprintf(
				"%s appears before %s.",
				capArticle(displayName),
				e.playerDisplayName(player),
			),
		},
	}
}

func (e *GameEngine) playerHasSummon(player *Player) bool {
	if e.monsterMgr == nil {
		return false
	}

	e.monsterMgr.mu.Lock()
	defer e.monsterMgr.mu.Unlock()

	for i := range e.monsterMgr.instances {
		inst := &e.monsterMgr.instances[i]

		if inst.Alive &&
			inst.CommanderID == player.FirstName {
			return true
		}
	}

	return false
}

func (e *GameEngine) castStatusSpell(player *Player, spell *SpellDef, args []string, showCastMessage bool) *CommandResult {

	// ---------------------------------------------------------
	// FIND TARGET
	// ---------------------------------------------------------

	if spell.ID == 130 || spell.ID == 212 {
		args = nil
	}

	// Default target is the caster.
	target := player

	if len(args) > 0 {
		targetArgs := args

		// Support: CAST ON BOB
		if strings.EqualFold(targetArgs[0], "ON") {
			targetArgs = targetArgs[1:]
		}

		if len(targetArgs) > 0 {
			targetName := strings.Join(targetArgs, " ")

			found := e.findPlayerInRoom(player, targetName)
			if found == nil {
				inst, def := e.findMonsterInRoom(player, targetName)

				if inst != nil && def != nil {
					duration := spell.Duration
					if duration == 0 {
						duration = 30 * time.Minute
					}

					duration = e.spellDuration(player, spell, duration)

					e.applyMonsterStatEffect(
						inst.ID,
						spell.ID,
						EffectSourceSpell,
						spell.StatusType,
						spell.DefBonus,
						duration,
						spell.Ticks,
					)

					return &CommandResult{}
				}

				return &CommandResult{
					Messages: []string{
						fmt.Sprintf("You don't see '%s' here.", targetName),
					},
				}
			}

			target = found
		}
	}

	casterName := e.playerDisplayName(player)
	targetName := e.playerDisplayName(target)
	selfCast := target == player

	// ---------------------------------------------------------
	// SPELL DURATION
	// ---------------------------------------------------------

	duration := spell.Duration
	if duration == 0 {
		duration = 30 * time.Minute
	}

	duration = e.spellDuration(player, spell, duration)

	// ---------------------------------------------------------
	// SPELL FAMILY / UPGRADE LOGIC
	// ---------------------------------------------------------

	// Check existing effects on the target, not the caster.
	prepareSpellFamilyEffect(target, spell)

	// ---------------------------------------------------------
	// APPLY STATUS EFFECT
	// ---------------------------------------------------------

	applied := target.ApplyStatEffect(
		spell.ID,
		EffectSourceSpell,
		spell.StatusType,
		spell.DefBonus,
		duration,
		spell.Ticks,
		spell.MaxDuration,
	)

	// Apply group-wide status spells.
	switch spell.ID {
	case 130, 212:
		e.applyGroupStatusSpell(player, spell, duration)
	}

	// Apply any state associated with the status effect.
	switch spell.StatusType {

	case InvisibilityEffect:
		target.Invisible = true
	}

	// ---------------------------------------------------------
	// BUILD MESSAGES
	// ---------------------------------------------------------

	result := &CommandResult{}

	if !selfCast {
		result.TargetName = targetName
	}

	// Casting announcement.
	if showCastMessage {

		if selfCast {

			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"You gesture and cast %s.",
					spell.Name,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures and casts %s.",
					casterName,
					spell.Name,
				),
			)

		} else {

			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"You gesture at %s and cast %s.",
					targetName,
					spell.Name,
				),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures at %s and casts %s.",
					casterName,
					targetName,
					spell.Name,
				),
			)

			result.TargetMsg = append(
				result.TargetMsg,
				fmt.Sprintf(
					"%s gestures at you and casts %s.",
					casterName,
					spell.Name,
				),
			)
		}
	}

	// ---------------------------------------------------------
	// SPELL STATUS MESSAGE
	// ---------------------------------------------------------

	statusMsg := spell.StatusMsg

	// Haste and Slow cancel each other rather than
	// applying the new effect.
	if !applied {
		switch spell.StatusType {

		case HasteBuff:
			statusMsg = "{target} [regain,regains] normal speed."

		case SlowDebuff:
			statusMsg = "{target} [return,returns] to normal speed."
		}
	}

	// Effect messages are displayed even when triggered
	// by a script or item rather than normal casting.
	if statusMsg != "" {

		playerTargetName := targetName

		if selfCast {
			playerTargetName = "you"
		}

		// Caster's perspective.
		result.Messages = append(
			result.Messages,
			formatStatusMsg(
				statusMsg,
				"You",
				playerTargetName,
				true,
			),
		)

		// Room's perspective.
		result.RoomBroadcast = append(
			result.RoomBroadcast,
			formatStatusMsg(
				statusMsg,
				casterName,
				targetName,
				false,
			),
		)

		// Target's perspective, if different from caster.
		if !selfCast {
			result.TargetMsg = append(
				result.TargetMsg,
				formatStatusMsg(
					statusMsg,
					casterName,
					"you",
					false,
				),
			)
		}
	}

	return result
}

func (e *GameEngine) castDamageSpell(player *Player, spell *SpellDef, args []string, spectacular bool, targetID ...int) *CommandResult {

	// ------------------------------------------------------------
	// FIND TARGET
	// ------------------------------------------------------------

	var inst *MonsterInstance
	var def *gameworld.MonsterDef

	targetName := strings.Join(args, " ")
	monsterID := -1

	if len(targetID) > 0 {

		// Explicit instance ID from a multi-target spell.
		monsterID = targetID[0]

	} else if len(args) == 0 &&
		player.CombatTarget != nil &&
		player.CombatTarget.IsMonster {

		// Auto-target current combat target.
		monsterID = player.CombatTarget.MonsterID
	}

	if monsterID >= 0 {

		if e.monsterMgr != nil {
			monsters := e.monsterMgr.MonstersInRoom(player.RoomNumber)

			for i := range monsters {

				candidate := &monsters[i]

				if candidate.ID != monsterID ||
					!candidate.Alive ||
					candidate.HasStatEffect(InvisibilityEffect) {
					continue
				}

				inst = candidate
				def = e.monsters[candidate.DefNumber]
				break
			}
		}

	} else if targetName != "" {

		inst, def = e.findMonsterInRoom(player, targetName)

	} else {

		return &CommandResult{
			Messages: []string{
				"Cast at what? Specify a target.",
			},
		}
	}

	if inst == nil || def == nil {

		if inst == nil || def == nil {

			var target *Player

			if monsterID < 0 && targetName != "" {
				switch {
				case strings.EqualFold(targetName, "self"),
					strings.EqualFold(targetName, "me"),
					strings.EqualFold(targetName, "myself"),
					strings.EqualFold(targetName, player.FirstName):

					target = player

				default:
					target = e.findPlayerInRoom(player, targetName)
				}
			}

			if target != nil {
				return e.castDamageSpellOnPlayer(
					player,
					target,
					spell,
					spectacular,
				)
			}

			if targetName == "" {
				return &CommandResult{
					Messages: []string{
						"You don't see your target here.",
					},
				}
			}

			return &CommandResult{
				Messages: []string{
					fmt.Sprintf("You don't see '%s' here.", targetName),
				},
			}
		}

		if targetName == "" {
			return &CommandResult{
				Messages: []string{
					"You don't see your target here.",
				},
			}
		}

		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("You don't see '%s' here.", targetName),
			},
		}
	}

	name := FormatMonsterName(def, e.monAdjs)
	article := "a "
	displayName := article + name
	casterName := e.playerDisplayName(player)

	// ------------------------------------------------------------
	// SPELL-SPECIFIC CASTING RESTRICTIONS
	// ------------------------------------------------------------

	switch spell.ID {

	case 116, 503: // Thunder Call, Call Lightning

		room := e.rooms[player.RoomNumber]

		if room == nil || !isOutdoorTerrain(room.Terrain) {
			return &CommandResult{
				Messages: []string{
					"You're indoors silly.  Your call to the heavens goes unanswered.",
				},
			}
		}

		weather := e.RegionWeather[room.Region]

		switch weather {
		case 5, 6, 7, 8, 11, 12, 13, 14:
			// Weather permits casting.
		default:
			return &CommandResult{
				Messages: []string{
					"There's no storm in the area.  Your call to the heavens goes unanswered.",
				},
			}
		}
	}

	// ------------------------------------------------------------
	// ROLL DAMAGE
	// ------------------------------------------------------------

	var dmg int

	if spell.ID == 220 || spell.ID == 221 {
		dmg = dancingWeaponDamage(player, spell)
	} else {
		dmg = rand.Intn(spell.DmgMax-spell.DmgMin+1) + spell.DmgMin
	}

	// Apply mastery bonus.
	dmg = e.applySpellMasteryDamage(player, spell, dmg)

	// ------------------------------------------------------------
	// MAGIC RESISTANCE
	// ------------------------------------------------------------

	if def.MagicResist > 0 {

		resistRoll := rand.Intn(100)

		if resistRoll < def.MagicResist {

			return &CommandResult{
				Messages: []string{
					fmt.Sprintf(
						"You gesture and cast %s at %s, but it resists the spell!",
						spell.Name,
						displayName,
					),
				},
				RoomBroadcast: []string{
					fmt.Sprintf(
						"%s casts %s at %s, but it resists!",
						casterName,
						spell.Name,
						displayName,
					),
				},
			}
		}
	}

	// ------------------------------------------------------------
	// DAMAGE-TYPE IMMUNITY
	// ------------------------------------------------------------

	if spell.DmgType == "undead" {

		// IMMUNITY 8 is special.
		// 0 = not undead-affectable
		// 1 = extremely powerful undead
		// 2 = greater undead
		// 3 = lesser undead

		undeadPower := def.Immunities[gameworld.ImmunityUndead]

		dmg = applyImmunity(dmg, undeadPower)

	} else if spell.DmgType == "slashing" {

		if level, ok := def.Immunities[gameworld.ImmunityEdged]; ok {
			dmg = applyImmunity(dmg, level)
		}

	} else if spell.DmgType != "" {

		immType := elementalImmunityType(spell.DmgType)

		if level, ok := def.Immunities[immType]; ok {
			dmg = applyImmunity(dmg, level)
		}
	}

	if dmg <= 0 {

		return &CommandResult{
			Messages: []string{
				fmt.Sprintf(
					"You cast %s at %s, but it seems unaffected!",
					spell.Name,
					displayName,
				),
			},
			RoomBroadcast: []string{
				fmt.Sprintf(
					"%s casts %s at %s!",
					casterName,
					spell.Name,
					displayName,
				),
			},
		}
	}

	// ------------------------------------------------------------
	// SPECTACULAR SUCCESS
	// ------------------------------------------------------------

	if spectacular {
		dmg *= 2
	}

	// ------------------------------------------------------------
	// SPELL FLAVOR
	// ------------------------------------------------------------

	flavorPlayer := fmt.Sprintf(
		"You form a bolt of energy and hurl it at %s!",
		displayName,
	)

	flavorRoom := fmt.Sprintf(
		"%s forms a bolt of energy and hurls it at %s!",
		casterName,
		displayName,
	)

	flavorDmg := fmt.Sprintf(
		"%s %s to %s. [%d Damage]",
		damageSeverity(dmg),
		spellDmgNoun(spell.DmgType),
		randomBodyPart(
			def.BodyType,
			def.BodyParts,
			e.bodyPartDefs,
			e.bodyTypeDefs,
			0,
		).Name,
		dmg,
	)

	// Damage-type-specific flavor.
	switch spell.DmgType {

	case "slashing":

		flavorDmg = fmt.Sprintf(
			"%s slash to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)

	case "heat":

		flavorPlayer = fmt.Sprintf(
			"You form a ball of flame and hurl it at %s!",
			displayName,
		)

		flavorRoom = fmt.Sprintf(
			"%s forms a ball of flame and hurls it at %s!",
			casterName,
			displayName,
		)

		flavorDmg = fmt.Sprintf(
			"%s burn to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)

	case "cold":

		flavorPlayer = fmt.Sprintf(
			"You form a freezing sphere from the air and hurl it at %s!",
			displayName,
		)

		flavorRoom = fmt.Sprintf(
			"%s forms a freezing sphere from the air and hurls it at %s!",
			casterName,
			displayName,
		)

		flavorDmg = fmt.Sprintf(
			"%s blast to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)

	case "electric":

		flavorPlayer = fmt.Sprintf(
			"You release a bolt of lightning at %s!",
			displayName,
		)

		flavorRoom = fmt.Sprintf(
			"%s releases a bolt of lightning at %s!",
			casterName,
			displayName,
		)

		flavorDmg = fmt.Sprintf(
			"%s shock to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)

	case "crushing":

		flavorPlayer = fmt.Sprintf(
			"You hurl a force blast at %s!",
			displayName,
		)

		flavorRoom = fmt.Sprintf(
			"%s hurls a force blast at %s!",
			casterName,
			displayName,
		)

		flavorDmg = fmt.Sprintf(
			"%s strike to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)

	case "undead":

		flavorPlayer = fmt.Sprintf(
			"You direct a surge of necromantic power at %s!",
			displayName,
		)

		flavorRoom = fmt.Sprintf(
			"%s directs a surge of necromantic power at %s!",
			casterName,
			displayName,
		)

		flavorDmg = fmt.Sprintf(
			"%s blast to %s. [%d Damage]",
			damageSeverity(dmg),
			randomBodyPart(
				def.BodyType,
				def.BodyParts,
				e.bodyPartDefs,
				e.bodyTypeDefs,
				0,
			).Name,
			dmg,
		)
	}

	// Override default flavor with the spell's StatusMsg.
	if spell.StatusMsg != "" {

		flavorPlayer = formatStatusMsg(
			spell.StatusMsg,
			"You",
			displayName,
			true,
		)

		flavorRoom = formatStatusMsg(
			spell.StatusMsg,
			casterName,
			displayName,
			false,
		)
	}

	// ------------------------------------------------------------
	// APPLY DAMAGE
	// ------------------------------------------------------------

	stunned := false
	knockedDown := false

	if spectacular {
		effectRoll := rand.Intn(100)

		stunned = effectRoll < 60 ||
			(effectRoll >= 65 && effectRoll < 70)

		knockedDown = effectRoll >= 60 && effectRoll < 70
	}

	damageResult := e.damageMonster(
		player, inst.ID, dmg, stunned, knockedDown,
	)

	killed := damageResult.Killed

	// ------------------------------------------------------------
	// TURN UNDEAD
	// ------------------------------------------------------------

	turned := false

	isTurnUndead :=
		spell.ID == 301 ||
			spell.ID == 302 ||
			spell.ID == 304

	if !killed && isTurnUndead {

		undeadPower := def.Immunities[gameworld.ImmunityUndead]

		if canTurnUndead(spell.ID, undeadPower) {

			spellcraft := player.Skills[23]

			turnChance := turnUndeadChance(
				spellcraft,
				undeadPower,
			)

			if rand.Intn(100)+1 <= turnChance {

				turned = true

				e.applyMonsterStatEffect(
					inst.ID,
					spell.ID,
					EffectSourceSpell,
					FearEffect,
					0,
					spell.Duration,
					spell.Ticks,
				)
			}
		}
	}

	// ------------------------------------------------------------
	// BUILD MESSAGES
	// ------------------------------------------------------------

	var msgs, roomMsgs []string

	msgs = append(
		msgs,
		fmt.Sprintf(
			"You gesture at %s.",
			displayName,
		),
	)

	roomMsgs = append(
		roomMsgs,
		fmt.Sprintf(
			"%s gestures at %s.",
			casterName,
			displayName,
		),
	)

	msgs = append(msgs, flavorPlayer)
	roomMsgs = append(roomMsgs, flavorRoom)

	msgs = append(msgs, flavorDmg)

	if damageResult.Stunned {
		msgs = append(msgs, "It is stunned!")

		roomMsgs = append(roomMsgs,
			fmt.Sprintf("The %s is stunned!", name))
	}

	if damageResult.KnockedDown {
		msgs = append(msgs, "It is knocked to the ground!")

		roomMsgs = append(roomMsgs,
			fmt.Sprintf("The %s is knocked to the ground!", name))
	}

	// ------------------------------------------------------------
	// SUCCESSFUL TURN
	// ------------------------------------------------------------

	if turned {

		msgs = append(
			msgs,
			fmt.Sprintf(
				"The %s recoils and flees!",
				name,
			),
		)

		roomMsgs = append(
			roomMsgs,
			fmt.Sprintf(
				"The %s recoils and flees!",
				name,
			),
		)

		// Immediate flee.
		e.monsterFlee(inst, def)

		// Disengage only if this is the current combat target.
		if player.CombatTarget != nil &&
			player.CombatTarget.IsMonster &&
			player.CombatTarget.MonsterID == inst.ID {

			player.CombatTarget = nil
			player.Joined = false
		}

	} else if !killed && isTurnUndead {

		msgs = append(
			msgs,
			fmt.Sprintf(
				"The %s resists being turned!",
				name,
			),
		)
	}

	if damageResult.BrokeCharm {

		msgs = append(
			msgs,
			fmt.Sprintf(
				"The pain snaps the %s out of the charm.",
				name,
			),
		)
	}

	if damageResult.DisruptedSpell {

		msgs = append(
			msgs,
			fmt.Sprintf(
				"%s%s's spell is disrupted!",
				article,
				name,
			),
		)
	}

	// ------------------------------------------------------------
	// MONSTER DEATH
	// ------------------------------------------------------------

	if killed {

		deathText := def.TextOverrides["TEXD"]

		if deathText == "" {
			deathText = "collapses, dead."
		}

		deathMsg := fmt.Sprintf(
			"%s%s %s",
			capArticle(articleFor(name, def.Unique)),
			name,
			deathText,
		)

		msgs = append(msgs, deathMsg)
		roomMsgs = append(roomMsgs, deathMsg)

		e.handleMonsterDeath(player, inst, def)

		// Only clear combat if we killed the current target.
		if player.CombatTarget != nil &&
			player.CombatTarget.IsMonster &&
			player.CombatTarget.MonsterID == inst.ID {

			player.CombatTarget = nil
			player.Joined = false
		}
	}

	return &CommandResult{
		Messages:      msgs,
		RoomBroadcast: roomMsgs,
	}
}

func (e *GameEngine) castDamageSpellOnPlayer(caster *Player, target *Player, spell *SpellDef, spectacular bool) *CommandResult {

	if caster != target {
		magicResistance := target.Level * 5

		for _, effect := range target.ActiveStatEffects {
			if effect.Stat == MagicResistance {
				magicResistance += effect.Modifier
			}
		}

		resistChance := 50 + magicResistance - (caster.Level * 5)
		resistChance = max(5, min(95, resistChance))

		if rand.Intn(100) < resistChance {
			return &CommandResult{
				Messages: []string{
					fmt.Sprintf("You cast %s at %s, but they resist the spell!",
						spell.Name, target.FirstName),
				},
				RoomBroadcast: []string{
					fmt.Sprintf("%s casts %s at %s, but the spell is resisted!",
						caster.FirstName, spell.Name, target.FirstName),
				},
			}
		}
	}

	dmg := rand.Intn(spell.DmgMax-spell.DmgMin+1) + spell.DmgMin
	dmg = e.applySpellMasteryDamage(caster, spell, dmg)

	if spectacular {
		dmg *= 2
	}

	var msgs []string
	var casterMsgs []string
	var roomMsgs []string

	wasUnconscious := target.Unconscious

	target.BodyPoints -= dmg

	if dmg > 0 {
		if target.RemoveStatEffect(CharmEffect) {
			msgs = append(msgs, "The pain snaps you out of the charm.")
		}

		if target.RemoveStatEffect(SleepEffect) {
			target.Sleeping = false
			msgs = append(msgs, "You wake up!")
		}

		if e.tryInterruptPlayerSpell(target) {
			msgs = append(msgs, "Your spell is disrupted!")
		}
	}

	msgs = append(msgs, fmt.Sprintf(
		"You are struck by %s! [%d Damage]",
		spell.Name,
		dmg,
	))

	casterName := e.playerDisplayName(caster)
	targetName := e.playerDisplayName(target)

	casterMsgs = append(casterMsgs, fmt.Sprintf(
		"You cast %s at %s! [%d Damage]",
		spell.Name,
		targetName,
		dmg,
	))

	roomMsgs = append(roomMsgs, fmt.Sprintf(
		"%s casts %s at %s!",
		casterName,
		spell.Name,
		targetName,
	))

	// ------------------------------------------------------------
	// STUN AND KNOCKDOWN
	// ------------------------------------------------------------

	if caster != target &&
		dmg > 0 &&
		target.BodyPoints > 0 &&
		!target.Dead &&
		!target.Unconscious {

		stunned := false
		knockedDown := false

		if spectacular {
			effectRoll := rand.Intn(100)

			stunned = effectRoll < 60 ||
				(effectRoll >= 65 && effectRoll < 70)

			knockedDown = effectRoll >= 60 && effectRoll < 70
		}

		if stunned && !target.Stunned {
			target.Stunned = true

			target.ApplyStatEffect(
				0,
				EffectStunned,
				StunnedEffect,
				-20,
				10*time.Second,
				0,
				0,
			)

			msgs = append(msgs, "You are stunned!")

			stunMsg := fmt.Sprintf(
				"%s is stunned!",
				targetName,
			)

			casterMsgs = append(casterMsgs, stunMsg)
			roomMsgs = append(roomMsgs, stunMsg)
		}

		if knockedDown && target.Position != 2 {
			target.Position = 2

			msgs = append(msgs,
				"You are knocked to the ground!")

			knockdownMsg := fmt.Sprintf(
				"%s is knocked to the ground!",
				targetName,
			)

			casterMsgs = append(casterMsgs, knockdownMsg)
			roomMsgs = append(roomMsgs, knockdownMsg)
		}
	}

	// ------------------------------------------------------------
	// DEATH AND UNCONSCIOUSNESS
	// ------------------------------------------------------------

	if target.BodyPoints <= -10 {
		target.BodyPoints = -10
		msgs = append(msgs,
			e.handlePlayerDeath(target, caster.FirstName)...,
		)
	} else if target.BodyPoints <= 0 && !wasUnconscious {
		target.BodyPoints = 0
		target.Unconscious = true

		target.ApplyStatEffect(
			0,
			EffectUnconscious,
			UnconsciousEffect,
			0,
			12*time.Second,
			0,
			0,
		)

		msgs = append(msgs, "You lose consciousness.")
	}

	// Self-cast or potion.
	if caster == target {
		return &CommandResult{
			Messages:    msgs,
			PlayerState: target,
		}
	}

	// PvP.
	if e.sendToPlayer != nil {
		e.sendToPlayer(target.FirstName, msgs)
	}

	if e.db != nil {
		go e.SavePlayer(context.Background(), target)
	}

	return &CommandResult{
		Messages:      casterMsgs,
		RoomBroadcast: roomMsgs,
	}
}

func durationByImmunity(base time.Duration, immunity int) time.Duration {
	switch immunity {
	case 0:
		return 0
	case 1:
		return base / 2
	case 2:
		return base
	case 3:
		return base * 3 / 2
	case 4:
		return base * 2
	default:
		return base
	}
}

func (e *GameEngine) castHealSpell(player *Player, spell *SpellDef, args []string, showCastMessage bool) *CommandResult {

	// ---------------------------------------------------------
	// FIND TARGET
	// ---------------------------------------------------------

	target := player

	if len(args) > 0 {
		targetName := strings.ToLower(strings.Join(args, " "))

		if targetName != "me" &&
			targetName != "myself" &&
			targetName != "self" {
			if found := e.findPlayerInRoom(player, targetName); found != nil {
				target = found
			} else {
				return &CommandResult{
					Messages: []string{"You don't see that here."},
				}
			}

		}
	}

	switch spell.ID {
	case 337: // Reconstruction
		if !target.Undead {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}

	case 316, 317, 318: // Body Restoration I, II, III
		if target.Undead {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}
	}

	casterName := e.playerDisplayName(player)
	targetName := e.playerDisplayName(target)
	selfCast := target == player

	result := &CommandResult{}

	if !selfCast {
		result.TargetName = targetName
	}

	// ---------------------------------------------------------
	// APPLY HEALING EFFECT
	// ---------------------------------------------------------

	var playerEffectMsg string
	var targetEffectMsg string
	var roomEffectMsg string

	switch spell.StatusType {

	case RemovePoison:
		// Remove ordinary poison (traps, etc.).
		target.RemoveStatEffectsBySource(EffectSourcePoison)

		// Remove magical Poison.
		target.RemoveActiveStatEffect(321, EffectSourceSpell)

		target.Poisoned = false

		if selfCast {
			playerEffectMsg = "The poison leaves your system."
		} else {
			playerEffectMsg = fmt.Sprintf(
				"The poison leaves %s's system.",
				targetName,
			)
			targetEffectMsg = "The poison leaves your system."
		}
	case RemoveDisease:
		target.RemoveStatEffectsBySource(EffectSourceDisease)
		target.Diseased = false

		if selfCast {
			playerEffectMsg = "The disease leaves your system."
		} else {
			playerEffectMsg = fmt.Sprintf(
				"The disease leaves %s's system.",
				targetName,
			)
			targetEffectMsg = "The disease leaves your system."
		}

	case StatFatigue:
		heal := rand.Intn(spell.HealMax-spell.HealMin+1) + spell.HealMin

		target.Fatigue += heal
		if target.Fatigue > target.MaxFatigue {
			target.Fatigue = target.MaxFatigue
		}

		if selfCast {
			playerEffectMsg = fmt.Sprintf(
				"You feel invigorated. [Fatigue: %d/%d]",
				target.Fatigue,
				target.MaxFatigue,
			)
		} else {
			playerEffectMsg = fmt.Sprintf(
				"%s looks invigorated.",
				targetName,
			)
			targetEffectMsg = fmt.Sprintf(
				"You feel invigorated. [Fatigue: %d/%d]",
				target.Fatigue,
				target.MaxFatigue,
			)
		}

		roomEffectMsg = fmt.Sprintf(
			"%s looks invigorated.",
			targetName,
		)

	case StatBodyPoint:
		fallthrough

	default:
		// Preserve default BodyPoint healing behavior.
		heal := rand.Intn(spell.HealMax-spell.HealMin+1) + spell.HealMin

		target.BodyPoints += heal
		if target.BodyPoints > target.MaxBodyPoints {
			target.BodyPoints = target.MaxBodyPoints
		}

		if selfCast {
			playerEffectMsg = fmt.Sprintf(
				"You feel a little better. [BP: %d/%d]",
				target.BodyPoints,
				target.MaxBodyPoints,
			)
		} else {
			playerEffectMsg = fmt.Sprintf(
				"%s is healed for %d body points.",
				targetName,
				heal,
			)
			targetEffectMsg = fmt.Sprintf(
				"You are healed for %d body points. [BP: %d/%d]",
				heal,
				target.BodyPoints,
				target.MaxBodyPoints,
			)
		}
	}

	// ---------------------------------------------------------
	// CASTING ANNOUNCEMENT
	// ---------------------------------------------------------

	if showCastMessage {

		castTarget := targetName
		if selfCast {
			castTarget = "yourself"
		}

		result.Messages = append(
			result.Messages,
			fmt.Sprintf(
				"You gesture and cast %s on %s.",
				spell.Name,
				castTarget,
			),
		)

		if selfCast {
			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures and casts %s.",
					casterName,
					spell.Name,
				),
			)
		} else {
			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf(
					"%s gestures and casts %s on %s.",
					casterName,
					spell.Name,
					targetName,
				),
			)

			result.TargetMsg = append(
				result.TargetMsg,
				fmt.Sprintf(
					"%s casts %s on you.",
					casterName,
					spell.Name,
				),
			)
		}
	}

	// ---------------------------------------------------------
	// SPELL STATUS MESSAGE
	// ---------------------------------------------------------

	if spell.StatusMsg != "" {

		playerTarget := targetName
		if selfCast {
			playerTarget = "you"
		}

		result.Messages = append(
			result.Messages,
			formatStatusMsg(
				spell.StatusMsg,
				"You",
				playerTarget,
				true,
			),
		)

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			formatStatusMsg(
				spell.StatusMsg,
				casterName,
				targetName,
				false,
			),
		)

		if !selfCast {
			result.TargetMsg = append(
				result.TargetMsg,
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					"you",
					false,
				),
			)
		}
	}

	// ---------------------------------------------------------
	// HEALING RESULT
	// ---------------------------------------------------------

	if playerEffectMsg != "" {
		result.Messages = append(result.Messages, playerEffectMsg)
	}

	if roomEffectMsg != "" && showCastMessage {
		result.RoomBroadcast = append(
			result.RoomBroadcast,
			roomEffectMsg,
		)
	}

	if targetEffectMsg != "" && !selfCast {
		result.TargetMsg = append(
			result.TargetMsg,
			targetEffectMsg,
		)
	}

	return result
}

func (e *GameEngine) castBuffSpell(player *Player, spell *SpellDef, args []string, showCastMessage bool) *CommandResult {

	msg := fmt.Sprintf("You gesture and cast %s.", spell.Name)

	buffDuration := spell.Duration
	if buffDuration == 0 {
		buffDuration = 30 * time.Minute
	}

	// Check for existing spell family effect
	prepareSpellFamilyEffect(player, spell)

	// Generic stat/status buff
	if spell.StatusType != 0 {

		player.ApplyStatEffect(
			spell.ID,
			EffectSourceSpell,
			spell.StatusType,
			spell.DefBonus,
			buffDuration,
			spell.Ticks,
			spell.MaxDuration,
		)

		result := &CommandResult{}

		if showCastMessage {
			result.Messages = append(
				result.Messages,
				fmt.Sprintf("You gesture and cast %s.", spell.Name),
			)

			result.RoomBroadcast = append(
				result.RoomBroadcast,
				fmt.Sprintf("%s gestures and casts %s.", e.playerDisplayName(player), spell.Name),
			)
		}

		if spell.StatusMsg != "" {
			result.Messages = append(result.Messages, spell.StatusMsg)
		}

		return result
	}

	switch spell.ID {
	case 202: // Enchantment I — enchant a weapon in inventory
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Enchant what? Specify a weapon in your inventory."}}
		}
		target := strings.ToLower(strings.Join(args, " "))
		for i, ii := range player.Inventory {
			def := e.items[ii.Archetype]
			if def == nil || !isWeapon(def.Type) {
				continue
			}
			name := strings.ToLower(e.getItemNounName(def))
			if !strings.HasPrefix(name, target) && !strings.Contains(name, target) {
				continue
			}
			// Check if already enchanted (Val1 > 0 means has magical edge bonus)
			if ii.Val1 > 0 {
				return &CommandResult{Messages: []string{"That weapon already has magical properties."}}
			}
			// Apply enchantment: +10 to hit via Val1
			player.Inventory[i].Val1 = 10
			itemName := e.formatItemName(def, ii.Adj1, ii.Adj2, ii.Adj3)
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("A soft glow surrounds %s and then sinks into it.", itemName)},
				RoomBroadcast: []string{fmt.Sprintf("A soft glow surrounds an item %s is holding.", e.playerDisplayName(player))},
			}
		}
		return &CommandResult{Messages: []string{"You don't have a weapon matching that."}}

	}

	return &CommandResult{
		Messages:      []string{msg},
		RoomBroadcast: []string{fmt.Sprintf("%s gestures and casts %s.", e.playerDisplayName(player), spell.Name)},
	}
}

func (e *GameEngine) castDefenseSpell(player *Player, spell *SpellDef, args []string) *CommandResult {

	buffDuration := spell.Duration
	if buffDuration == 0 {
		buffDuration = 30 * time.Minute
	}

	prepareSpellFamilyEffect(player, spell)

	player.ApplyStatEffect(
		spell.ID,
		EffectSourceSpell,
		DefensiveBuff,
		spell.DefBonus,
		buffDuration,
		spell.Ticks,
		spell.MaxDuration,
	)

	return &CommandResult{
		Messages: []string{
			fmt.Sprintf(
				"You gesture and cast %s. A protective force surrounds you! (+%d defense)",
				spell.Name,
				spell.DefBonus,
			),
		},
		RoomBroadcast: []string{
			fmt.Sprintf("%s gestures and casts %s.", e.playerDisplayName(player), spell.Name),
		},
	}
}

func (e *GameEngine) applyGroupStatusSpell(player *Player, spell *SpellDef, duration time.Duration) {
	for _, member := range e.getGroupMembers(player) {
		// The caster already received the effect in castStatusSpell.
		if member != player {
			prepareSpellFamilyEffect(member, spell)

			member.ApplyStatEffect(
				spell.ID,
				EffectSourceSpell,
				spell.StatusType,
				spell.DefBonus,
				duration,
				spell.Ticks,
				spell.MaxDuration,
			)

			if spell.StatusType == InvisibilityEffect {
				member.Invisible = true
			}

			if e.sendToPlayer != nil && spell.StatusMsg != "" {
				e.sendToPlayer(member.FirstName, []string{
					formatStatusMsg(
						spell.StatusMsg,
						player.FirstName,
						"you",
						false,
					),
				})
			}
		}

		// Include commanded creatures belonging to each group member,
		// including the caster.
		for _, idx := range e.getCommandedFollowers(member, player.RoomNumber) {
			e.monsterMgr.mu.Lock()

			if idx >= 0 && idx < len(e.monsterMgr.instances) {
				inst := &e.monsterMgr.instances[idx]

				if inst.Alive &&
					inst.RoomNumber == player.RoomNumber &&
					inst.CommanderID == member.FirstName &&
					inst.Following == member.FirstName {

					inst.ApplyStatEffect(
						spell.ID,
						EffectSourceSpell,
						spell.StatusType,
						spell.DefBonus,
						duration,
						spell.Ticks,
					)
				}
			}

			e.monsterMgr.mu.Unlock()
		}
	}
}

func turnUndeadChance(spellcraft int, undeadPower int) int {
	chance := 40 + spellcraft*5

	switch undeadPower {
	case 3: // lesser undead
		// no penalty

	case 2: // greater undead
		chance -= 25

	case 1: // extremely powerful undead
		chance -= 50
	}

	if chance < 5 {
		chance = 5
	}
	if chance > 95 {
		chance = 95
	}

	return chance
}
func canTurnUndead(spellID int, undeadPower int) bool {
	switch spellID {
	case 301: // Turn Undead I - lesser undead
		return undeadPower == 3

	case 302: // Turn Undead II - lesser and greater undead
		return undeadPower >= 2

	case 304: // Turn Undead III -
		return undeadPower > 1

	default:
		return false
	}
}

func addItemAdjective(item *InventoryItem, adj int) bool {
	if item == nil || adj <= 0 {
		return false
	}

	// Don't add the same adjective twice.
	if item.Adj1 == adj || item.Adj2 == adj || item.Adj3 == adj {
		return false
	}

	if item.Adj1 == 0 {
		item.Adj1 = adj
		return true
	}

	if item.Adj2 == 0 {
		item.Adj2 = adj
		return true
	}

	if item.Adj3 == 0 {
		item.Adj3 = adj
		return true
	}

	// All adjective slots are already occupied.
	return false
}

func removeItemAdjective(adj1, adj2, adj3 *int, adj int) {
	if adj <= 0 {
		return
	}

	if *adj1 == adj {
		*adj1 = 0
	}
	if *adj2 == adj {
		*adj2 = 0
	}
	if *adj3 == adj {
		*adj3 = 0
	}
}

func (e *GameEngine) traitAdjective(traitName string) int {
	trait := e.traits[strings.ToUpper(traitName)]
	if trait == nil || trait.Power <= 0 {
		return 0
	}

	for _, block := range trait.Scripts {
		if strings.ToUpper(block.Type) != "ADJDEF" || len(block.Args) == 0 {
			continue
		}

		adj, err := strconv.Atoi(block.Args[0])
		if err != nil {
			continue
		}

		return adj
	}

	return 0
}

func (e *GameEngine) castUtilitySpell(ctx context.Context, player *Player, spell *SpellDef, args []string) *CommandResult {

	result := &CommandResult{}

	// ------------------------------------------------------------
	// RESOLVE TARGETS
	// ------------------------------------------------------------

	if len(args) > 0 && strings.EqualFold(args[0], "on") {
		args = args[1:]
	}

	targetName := strings.Join(args, " ")
	casterName := e.playerDisplayName(player)

	var target *Player

	if targetName != "" {
		target = e.findPlayerInRoom(player, targetName)
	}

	// Avoid looking up monsters when no target was supplied.
	// Item-targeted spells perform their own lookup.
	inst, def := e.findMonsterInRoom(player, targetName)

	if targetName == "" {
		inst = nil
		def = nil
	}

	switch spell.ID {
	case 215: // Scry
		return e.castScrySpell(player, spell, args)
	case 205, 206, 214, 308, 309, 310:
		return e.castDominationSpell(player, spell, inst, def)
	case 213, 222, 531: // Bend Space I  II / Tree Door
		if spell.ID == 531 && !e.roomHasNoun(player.RoomNumber, "tree", "trees") {
			return &CommandResult{Messages: []string{
				"There is no suitable tree here.",
			}}
		}

		return e.castTeleportSpell(ctx, player, spell, args)

	case 516: // Wall of Thorns

		if _, exists := e.getRoomEffect(player.RoomNumber, 516); exists {
			return &CommandResult{
				Messages: []string{
					"A wall of thorns already exists here.",
				},
			}
		}

		e.addRoomEffect(player.RoomNumber, RoomEffect{
			SpellID:   spell.ID,
			Caster:    player.FirstName,
			ExpiresAt: time.Now().Add(spell.Duration),
		})

		result.Messages = []string{
			formatStatusMsg(
				spell.StatusMsg,
				"You",
				"",
				true,
			),
		}

		result.RoomBroadcast = []string{
			formatStatusMsg(
				spell.StatusMsg,
				casterName,
				"",
				false,
			),
		}

	case 501, 502: // Call Storm / Disperse Storm
		return e.castWeatherSpell(player, spell)
	case 114: // Mystic Key
		result = e.castMysticKey(player, args)

	case 407: // Analyze Ore
		if len(args) == 0 {
			return &CommandResult{
				Messages: []string{"Analyze what?"},
			}
		}

		return e.doAnalyze(ctx, player, args, true)

	case 338: // Unstun

		if targetName == "" {
			result.Messages = []string{"Cast at what?"}
			break
		}

		// PLAYER TARGET
		if target != nil {
			if !target.Stunned {
				result.Messages = []string{"Nothing happens."}
				break
			}

			target.RemoveStatEffect(StunnedEffect)
			target.Stunned = false

			name := e.playerDisplayName(target)

			result.TargetName = name

			result.Messages = []string{
				formatStatusMsg(
					spell.StatusMsg,
					"You",
					name,
					true,
				),
			}

			result.TargetMsg = []string{
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					"you",
					false,
				),
			}

			result.RoomBroadcast = []string{
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					name,
					false,
				),
			}

			break
		}

		// MONSTER TARGET
		if inst != nil && def != nil {

			if !e.removeMonsterStatEffect(inst.ID, StunnedEffect) {
				result.Messages = []string{"Nothing happens."}
				break
			}

			name := FormatMonsterName(def, e.monAdjs)
			name = articleFor(name, def.Unique) + name

			result.Messages = []string{
				formatStatusMsg(
					spell.StatusMsg,
					"You",
					name,
					true,
				),
			}

			result.RoomBroadcast = []string{
				formatStatusMsg(
					spell.StatusMsg,
					casterName,
					name,
					false,
				),
			}

			break
		}

		result.Messages = []string{"You don't see that here."}
	case 405: // See Hidden

		result.Messages = []string{
			"You narrow your eyes and gaze about the area.",
		}

		// PLAYERS
		if e.sessions != nil {
			for _, target := range e.sessions.OnlinePlayers() {
				if target == nil || target == player {
					continue
				}

				if target.RoomNumber != player.RoomNumber {
					continue
				}

				// Invisibility takes precedence over hiding.
				if _, ok := target.HasStatEffect(InvisibilityEffect); ok {
					result.Messages = append(
						result.Messages,
						"You see something.",
					)
					continue
				}

				if target.Hidden {
					result.Messages = append(
						result.Messages,
						fmt.Sprintf(
							"You see %s.",
							e.playerDisplayName(target),
						),
					)
				}
			}
		}

		// MONSTERS
		if e.monsterMgr != nil {
			e.monsterMgr.mu.RLock()

			for _, inst := range e.monsterMgr.instances {
				if !inst.Alive {
					continue
				}

				if inst.RoomNumber != player.RoomNumber {
					continue
				}

				if inst.HasStatEffect(InvisibilityEffect) {
					result.Messages = append(
						result.Messages,
						"You see something.",
					)
				}
			}

			e.monsterMgr.mu.RUnlock()
		}

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			fmt.Sprintf(
				"%s narrows their eyes and gazes carefully about the area.",
				casterName,
			),
		)

	case 401: // Dispel Lesser Magic

		// NO TARGET = SELF
		if targetName == "" {
			target = player
		}

		// PLAYER TARGET
		if target != nil {
			removed, ok := e.dispelRandomPlayerSpellEffect(
				target,
				spell,
			)

			if !ok {
				result.Messages = []string{"Nothing happens."}
				break
			}

			name := e.playerDisplayName(target)

			result.Messages = []string{
				fmt.Sprintf(
					"A deep red light twinkles around %s.",
					name,
				),
			}

			if removedSpell := FindSpellByID(removed.EffectID); removedSpell != nil {

				if target == player {
					result.Messages = append(
						result.Messages,
						fmt.Sprintf(
							"The effects of %s are dispelled.",
							removedSpell.Name,
						),
					)
				} else {
					result.Messages = append(
						result.Messages,
						fmt.Sprintf(
							"The effects of %s are dispelled from %s.",
							removedSpell.Name,
							name,
						),
					)
				}
			}

			break
		}

		// MONSTER TARGET
		if inst != nil && def != nil {
			e.monsterMgr.mu.Lock()

			removed, ok := e.dispelRandomMonsterSpellEffect(
				inst,
				spell,
			)

			e.monsterMgr.mu.Unlock()

			if !ok {
				result.Messages = []string{"Nothing happens."}
				break
			}

			name := FormatMonsterName(def, e.monAdjs)
			name = articleFor(name, def.Unique) + name

			result.Messages = []string{
				fmt.Sprintf(
					"A deep red light twinkles around %s.",
					name,
				),
			}

			if removedSpell := FindSpellByID(removed.EffectID); removedSpell != nil {
				result.Messages = append(
					result.Messages,
					fmt.Sprintf(
						"The effects of %s are dispelled from %s.",
						removedSpell.Name,
						name,
					),
				)
			}

			break
		}

		result.Messages = []string{
			"What are you referring to? Please be more specific.",
		}

	case 230: // Disjunction

		roomNum := player.RoomNumber

		result.Messages = []string{
			"A wave of deep red light emanates from you.",
		}

		result.RoomBroadcast = []string{
			fmt.Sprintf(
				"A wave of deep red light emanates from %s.",
				player.FirstName,
			),
		}

		// DISPEL CASTER
		for {
			removed, ok := e.dispelRandomPlayerSpellEffect(player, spell)
			if !ok {
				break
			}

			if removedSpell := FindSpellByID(removed.EffectID); removedSpell != nil {
				result.Messages = append(
					result.Messages,
					fmt.Sprintf(
						"The effects of %s are dispelled.",
						removedSpell.Name,
					),
				)
			}
		}

		// DISPEL ALL OTHER PLAYERS
		if e.sessions != nil {
			for _, p := range e.sessions.OnlinePlayers() {
				if p == player || p.RoomNumber != roomNum {
					continue
				}

				var msgs []string

				for {
					removed, ok := e.dispelRandomPlayerSpellEffect(p, spell)
					if !ok {
						break
					}

					if removedSpell := FindSpellByID(removed.EffectID); removedSpell != nil {
						msgs = append(msgs, fmt.Sprintf(
							"The effects of %s are dispelled.",
							removedSpell.Name,
						))
					}
				}

				if len(msgs) > 0 {
					e.sendToPlayer(p.FirstName, msgs)
				}
			}
		}

		// DISPEL ALL MONSTERS
		if e.monsterMgr != nil {
			e.monsterMgr.mu.Lock()

			for i := range e.monsterMgr.instances {
				m := &e.monsterMgr.instances[i]

				if !m.Alive || m.RoomNumber != roomNum {
					continue
				}

				for {
					removed, ok := e.dispelRandomMonsterSpellEffect(m, spell)
					if !ok {
						break
					}

					if removedSpell := FindSpellByID(removed.EffectID); removedSpell != nil {
						if mdef := e.monsters[m.DefNumber]; mdef != nil {
							name := FormatMonsterName(mdef, e.monAdjs)
							name = articleFor(name, mdef.Unique) + name

							msg := fmt.Sprintf(
								"The effects of %s are dispelled from %s.",
								removedSpell.Name,
								name,
							)

							result.Messages = append(result.Messages, msg)
							result.RoomBroadcast = append(result.RoomBroadcast, msg)
						}
					}
				}
			}

			e.monsterMgr.mu.Unlock()
		}

		// DISPEL ALL ROOM SPELLS
		e.dispelRoomEffects(roomNum)

	case 406, 250: // Dispel Invisibility / Revelation

		result = e.revealRoom(player, spell.ID == 250)

		msg := "You gesture, sending a wave of magic through the area."

		if spell.ID == 250 {
			msg = "You gesture, sending a wave of shimmering light through the area."
		}

		if len(result.Messages) == 0 {
			result.Messages = append(result.Messages, "Nothing happens.")
		}

		result.Messages = append([]string{msg}, result.Messages...)

	case 228: // Identify

		result = e.doItemInteraction(
			ctx,
			player,
			"IDENTIFY",
			args,
		)

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			fmt.Sprintf(
				"%s gestures thoughtfully, studying something nearby.",
				casterName,
			),
		)

	case 400: // Detect Magic

		result = e.doItemInteraction(
			ctx,
			player,
			"DETECTMAGIC",
			args,
		)

		// If item lookup failed, keep the lookup message.
		if len(result.Messages) > 0 {
			return result
		}

		switch {
		case result.MagicPower == 0:
			result.Messages = []string{
				"You sense no magic.",
			}

		case result.MagicPower == 1:
			result.Messages = []string{
				"You sense a faint magical aura.",
			}

		case result.MagicPower <= 3:
			result.Messages = []string{
				"You sense a noticeable magical aura.",
			}

		case result.MagicPower <= 6:
			result.Messages = []string{
				"You sense a strong magical aura.",
			}

		default:
			result.Messages = []string{
				"You sense an overwhelming magical aura.",
			}
		}

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			fmt.Sprintf(
				"%s gestures thoughtfully, studying something nearby for signs of magic.",
				casterName,
			),
		)

	case 505: // Freedom

		player.RemoveStatEffect(RestrainedEffect)

		return &CommandResult{
			Messages: []string{
				"You gesture and your restraints melt away.",
			},
			RoomBroadcast: []string{
				casterName + " gestures and breaks free of their restraints.",
			},
		}

	case 533: // Commune with Nature

		room := e.rooms[player.RoomNumber]

		if room == nil || !isOutdoorTerrain(room.Terrain) {
			return &CommandResult{
				Messages: []string{
					"You are too far removed from nature to commune with its spirits.",
				},
			}
		}

		question := strings.Join(args, " ")

		if question == "" {
			question = "Seeks knowledge of the surrounding area."
		}

		reportText := fmt.Sprintf(
			"[COMMUNE WITH NATURE] %s (room %d, %s): %s",
			player.FirstName,
			player.RoomNumber,
			room.Name,
			question,
		)

		e.Events.Publish("report", reportText)

		return &CommandResult{
			Messages: []string{
				"You close your eyes and reach out to the spirits of nature.",
				"You sense that your thoughts have been heard.",
			},
			RoomBroadcast: []string{
				fmt.Sprintf("%s closes their eyes and quietly communes with nature.", player.FirstName),
			},
			GMBroadcast:    []string{reportText},
			LogEventType:   "report",
			LogEventDetail: reportText,
		}

	default:
		result.Messages = []string{
			fmt.Sprintf(
				"You gesture and cast %s.",
				spell.Name,
			),
		}
	}

	return result
}

func (e *GameEngine) getWeatherState(region int) int {
	e.weatherMu.RLock()
	defer e.weatherMu.RUnlock()

	return e.RegionWeather[region]
}

func (e *GameEngine) castWeatherSpell(player *Player, spell *SpellDef) *CommandResult {

	room := e.rooms[player.RoomNumber]

	if room == nil || !isOutdoorTerrain(room.Terrain) {
		return &CommandResult{
			Messages: []string{
				"You must be outdoors to cast this spell.",
			},
		}
	}

	casterName := e.playerDisplayName(player)

	switch spell.ID {

	case 501: // Call Storm

		e.shiftWeather(room.Region, 1)

		return &CommandResult{
			Messages: []string{
				"You call upon the forces of nature to summon a storm.",
			},
			RoomBroadcast: []string{
				fmt.Sprintf(
					"%s raises their arms toward the heavens.",
					casterName,
				),
			},
		}

	case 502: // Disperse Storm

		e.shiftWeather(room.Region, -1)

		return &CommandResult{
			Messages: []string{
				"You call upon the forces of nature to calm the skies.",
			},
			RoomBroadcast: []string{
				fmt.Sprintf(
					"%s makes a sweeping gesture toward the sky.",
					casterName,
				),
			},
		}
	}

	return &CommandResult{
		Messages: []string{"Nothing happens."},
	}
}

// spellDmgNoun returns a damage noun for the spell's damage type.
func spellDmgNoun(dmgType string) string {
	switch dmgType {
	case "heat":
		return "burn"
	case "cold":
		return "blast"
	case "electric":
		return "shock"
	case "crushing":
		return "strike"
	default:
		return "blast"
	}
}

func (e *GameEngine) castDominationSpell(player *Player, spell *SpellDef, inst *MonsterInstance, def *gameworld.MonsterDef) *CommandResult {

	if inst == nil || def == nil || e.monsterMgr == nil {
		return &CommandResult{
			Messages: []string{"You don't see your target here."},
		}
	}

	// Resolve the actual monster instance, not the lookup copy.
	monsterID := inst.ID

	e.monsterMgr.mu.Lock()
	defer e.monsterMgr.mu.Unlock()

	// Only one dominated creature per player.
	// Includes Command, Domination and Control Undead.
	for i := range e.monsterMgr.instances {
		creature := &e.monsterMgr.instances[i]

		if creature.Alive &&
			strings.EqualFold(creature.CommanderID, player.FirstName) &&
			creature.HasStatEffect(DominationEffect) {

			return &CommandResult{
				Messages: []string{
					"You already have a creature under your domination.",
				},
			}
		}
	}

	inst = nil

	for i := range e.monsterMgr.instances {
		candidate := &e.monsterMgr.instances[i]

		if candidate.ID == monsterID &&
			candidate.Alive &&
			candidate.RoomNumber == player.RoomNumber {

			inst = candidate
			break
		}
	}

	if inst == nil {
		return &CommandResult{
			Messages: []string{"You don't see your target here."},
		}
	}

	// Reject creatures already under someone's control.
	if inst.CommanderID != "" {
		return &CommandResult{
			Messages: []string{"That creature is already under control."},
		}
	}

	// ------------------------------------------------------------
	// RESISTANCE
	// ------------------------------------------------------------

	controlUndead := spell.ID >= 308 && spell.ID <= 310
	undeadClass := def.Immunities[gameworld.ImmunityUndead]

	if controlUndead {

		// Control Undead is based on undead classification,
		// not remaining Body Points.
		//
		// 0 = Not undead
		// 1 = Greater undead
		// 2 = Intermediate undead
		// 3 = Lesser undead
		//
		// Control Undead I   requires 3
		// Control Undead II  requires 2 or higher
		// Control Undead III requires 1 or higher

		if undeadClass == 0 || undeadClass < spell.DefBonus {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}

	} else {

		// Command and Domination cannot affect undead.
		if undeadClass != 0 {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}

		// Reject creatures explicitly immune to life magic.
		if immunity, exists := def.Immunities[gameworld.ImmunityLife]; exists && immunity == 0 {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}

		// Living creatures resist based on remaining Body Points.
		if inst.CurrentHP > spell.DefBonus {
			return &CommandResult{
				Messages: []string{"Nothing happens."},
			}
		}
	}

	// ------------------------------------------------------------
	// ESTABLISH CONTROL
	// ------------------------------------------------------------

	inst.CommanderID = player.FirstName
	inst.ControlType = "SUMMONED"
	inst.Guarding = ""
	inst.Following = player.FirstName

	// Clear existing combat targets.
	inst.Target = ""
	inst.TargetMonsterID = -1

	// Apply the timed domination effect.
	inst.ApplyStatEffect(
		spell.ID,
		EffectSourceSpell,
		DominationEffect,
		0,
		spell.Duration,
		0,
	)

	// Disengage the caster from the dominated creature.
	if player.CombatTarget != nil &&
		player.CombatTarget.IsMonster &&
		player.CombatTarget.MonsterID == inst.ID {

		player.CombatTarget = nil
		player.Joined = false
	}

	name := FormatMonsterName(def, e.monAdjs)
	article := articleFor(name, def.Unique)

	return &CommandResult{
		Messages: []string{
			fmt.Sprintf(
				"%s%s falls under your control.",
				capArticle(article),
				name,
			),
		},
		RoomBroadcast: []string{
			fmt.Sprintf(
				"%s%s falls under the control of %s.",
				capArticle(article),
				name,
				e.playerDisplayName(player),
			),
		},
	}
}

func prepareSpellFamilyEffect(player *Player, spell *SpellDef) {
	if spell.Family == "" {
		return
	}

	for i := len(player.ActiveStatEffects) - 1; i >= 0; i-- {
		effect := player.ActiveStatEffects[i]

		if effect.Source != EffectSourceSpell {
			continue
		}

		existingSpell := FindSpellByID(effect.EffectID)
		if existingSpell == nil || existingSpell.Family != spell.Family {
			continue
		}

		// Preserve the same spell if its duration can stack.
		if effect.EffectID == spell.ID && spell.MaxDuration > 0 {
			continue
		}

		// Remove any incompatible spell in this family.
		player.ActiveStatEffects = append(
			player.ActiveStatEffects[:i],
			player.ActiveStatEffects[i+1:]...,
		)
	}
}

func (e *GameEngine) identifyItem(player *Player, item *InventoryItem) []string {
	if player == nil || item == nil {
		return []string{"You cannot identify that."}
	}

	def := e.items[item.Archetype]
	if def == nil {
		return []string{"You cannot identify that."}
	}

	// Identification belongs to this specific item instance.
	item.Identified = true

	// Apply identification adjectives from magical traits.
	applyTrait := func(traitName string) {
		adj := e.traitAdjective(traitName)
		if adj > 0 {
			addItemAdjective(item, adj)
		}
	}

	// Archetype traits first.
	for _, traitName := range def.Traits {
		applyTrait(traitName)
	}

	// Instance traits second.
	for _, traitName := range item.Traits {
		applyTrait(traitName)
	}

	itemName := e.formatItemName(
		def,
		item.Adj1,
		item.Adj2,
		item.Adj3,
	)

	messages := []string{
		fmt.Sprintf("You identify %s.", itemName),
	}

	enchantments := e.itemEnchantments(item, def)

	if len(enchantments) == 0 {
		messages = append(messages, "You detect no magical enchantments.")
	} else {
		if len(enchantments) == 1 {
			messages = append(messages, "It bears the following enchantment:")
		} else {
			messages = append(messages, "It bears the following enchantments:")
		}

		for _, enchantment := range enchantments {
			messages = append(messages, "  "+enchantment)
		}
	}
	return messages
}

func (e *GameEngine) dispelRandomPlayerSpellEffect(target *Player, dispelSpell *SpellDef) (*StatEffect, bool) {

	if target == nil || dispelSpell == nil {
		return nil, false
	}

	var eligible []StatEffect
	now := time.Now()

	for _, effect := range target.ActiveStatEffects {

		if effect.Source != EffectSourceSpell {
			continue
		}

		effectSpell := FindSpellByID(effect.EffectID)
		if effectSpell == nil {
			continue
		}

		// Periodic effects use ExpiresAt as their next tick time.
		isPeriodic := effect.Ticks > 0 &&
			effectSpell.TickSpeed > 0

		// Ignore expired effects, but not pending periodic ticks.
		if !effect.Permanent &&
			!isPeriodic &&
			!effect.ExpiresAt.After(now) {

			continue
		}

		// Disjunction ignores spell level restrictions.
		if dispelSpell.ID != 230 &&
			effectSpell.Level > dispelSpell.Level {

			continue
		}

		eligible = append(eligible, effect)
	}

	if len(eligible) == 0 {
		return nil, false
	}

	chosen := eligible[rand.Intn(len(eligible))]

	if !target.RemoveActiveStatEffect(chosen.EffectID, chosen.Source) {
		return nil, false
	}

	return &chosen, true
}

func (e *GameEngine) dispelRandomMonsterSpellEffect(target *MonsterInstance, dispelSpell *SpellDef) (*StatEffect, bool) {
	if target == nil || dispelSpell == nil {
		return nil, false
	}

	var eligible []StatEffect
	now := time.Now()

	for _, effect := range target.ActiveStatEffects {
		if effect.Source != EffectSourceSpell {
			continue
		}

		if !effect.Permanent && !effect.ExpiresAt.After(now) {
			continue
		}

		effectSpell := FindSpellByID(effect.EffectID)
		if effectSpell == nil {
			continue
		}

		if dispelSpell.ID != 230 && effectSpell.Level > dispelSpell.Level {
			continue
		}

		eligible = append(eligible, effect)
	}

	if len(eligible) == 0 {
		return nil, false
	}

	chosen := eligible[rand.Intn(len(eligible))]

	if !target.RemoveActiveStatEffect(chosen.EffectID, chosen.Source) {
		return nil, false
	}

	return &chosen, true
}

func (p *Player) SpellMasteryRank(spellID int) int {
	if p == nil || p.SpellMastery == nil {
		return 0
	}

	return p.SpellMastery[spellID]
}

func maxSpellMastery(spell *SpellDef) int {
	if spell == nil {
		return 0
	}

	// Full mastery = spell level + 1.
	return spell.Level + 1
}

func minimumSpellMana(spell *SpellDef) int {
	if spell == nil {
		return 0
	}

	// Half the original mana cost, rounded down.
	// Original mana cost is the spell's level.
	return spell.Level / 2
}

func (e *GameEngine) effectiveSpellMastery(player *Player, spell *SpellDef) int {
	if player == nil || spell == nil {
		return 0
	}

	rank := player.SpellMasteryRank(spell.ID)
	if rank <= 0 {
		return 0
	}

	// Mastery benefits are suppressed while the caster
	// is affected by a time-altering spell.
	_, hasHaste := player.HasStatEffect(HasteBuff)
	_, hasSlow := player.HasStatEffect(SlowDebuff)

	if hasHaste || hasSlow {
		return 0
	}

	return rank
}

func (e *GameEngine) spellManaCost(player *Player, spell *SpellDef) int {
	if spell == nil {
		return 0
	}

	base := spell.Level
	if base < 1 {
		base = 1
	}

	rank := e.effectiveSpellMastery(player, spell)

	if rank <= 0 {
		return base
	}

	cost := base - (rank * 2)

	minCost := base / 2
	if minCost < 1 {
		minCost = 1
	}

	if cost < minCost {
		cost = minCost
	}

	return cost
}

func (e *GameEngine) spellCastTime(player *Player, spell *SpellDef) int {
	if spell == nil {
		return 0
	}

	castTime := spell.CastTime

	// Historical rule specifically says mastery reduces
	// three-second casting time to two seconds.
	if e.effectiveSpellMastery(player, spell) > 0 &&
		castTime == 3 {
		return 2
	}

	return castTime
}

func (e *GameEngine) applySpellMasteryDamage(player *Player, spell *SpellDef, damage int) int {
	if player == nil || spell == nil {
		return damage
	}

	rank := e.effectiveSpellMastery(player, spell)

	if rank <= 0 {
		return damage
	}

	// Reconstruction based on the historical description of
	// approximately 1.5 points/rank. We're choosing +2/rank.
	return damage + (rank * 2)
}

func (e *GameEngine) canTeleport(fromRoom, toRoom int) bool {
	source := e.rooms[fromRoom]
	dest := e.rooms[toRoom]

	if source == nil || dest == nil {
		return false
	}

	if source.Region != dest.Region {
		return false
	}

	region := e.regions[source.Region]
	return region != nil && region.TeleportAllowed
}

func (e *GameEngine) castScrySpell(player *Player, spell *SpellDef, args []string) *CommandResult {
	fail := func() *CommandResult {
		return &CommandResult{
			Messages: []string{
				"Unknown mark.",
				"Spell fizzles.",
			},
		}
	}

	if len(args) == 0 {
		return fail()
	}

	mark, err := strconv.Atoi(args[0])
	if err != nil || mark < 1 || mark > 10 {
		return fail()
	}

	destRoom, ok := player.Marks[mark]
	if !ok {
		return fail()
	}

	source := e.rooms[player.RoomNumber]
	dest := e.rooms[destRoom]

	if source == nil || dest == nil {
		return fail()
	}

	if source.Region != dest.Region {
		return &CommandResult{
			Messages: []string{
				"Your vision fails to materialize.",
				"Spell fizzles.",
			},
		}
	}

	messages := []string{spell.StatusMsg}
	messages = append(messages, e.remoteLook(player, destRoom)...)

	if e.sessions != nil {
		for _, p := range e.sessions.OnlinePlayers() {
			if p == player || p.RoomNumber != destRoom {
				continue
			}

			e.sendToPlayer(p.FirstName, []string{
				"You have a brief yet distinct feeling that you are being watched.",
			})
		}
	}

	return &CommandResult{
		Messages: messages,
	}
}

func (e *GameEngine) castTeleportSpell(ctx context.Context, player *Player, spell *SpellDef, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{
			"Which marked location?",
		}}
	}

	mark, err := strconv.Atoi(args[0])
	if err != nil || mark < 1 || mark > 10 {
		return &CommandResult{Messages: []string{
			"Mark number must be 1-10.",
		}}
	}

	destRoom, ok := player.Marks[mark]
	if !ok {
		return &CommandResult{Messages: []string{
			"You have not set that mark.",
		}}
	}

	oldRoom := player.RoomNumber

	if !e.canTeleport(oldRoom, destRoom) {
		return &CommandResult{Messages: []string{
			"You feel like your entrails just turned inside out, but nothing else happens.",
		}}
	}

	// Bend Space I and Tree Door teleport only the caster.
	members := []*Player{player}

	// Bend Space II teleports the entire group.
	if spell.ID == 222 {
		members = e.getGroupMembers(player)
	}

	// Move all players and their commanded followers.
	for _, member := range members {
		member.ResetRoomVars()
		member.Joined = false
		member.CombatTarget = nil
		member.Submitting = false
		member.RoomNumber = destRoom

		e.SavePlayer(ctx, member)

		e.moveCommandedFollowers(member, oldRoom, destRoom)
	}

	// Build messages after everyone has arrived.
	// This ensures LOOK includes the other group members.
	transitionMsg := "The color and detail of your surroundings swirl together. After a brief moment..."

	result := e.doLook(player)

	result.Messages = append([]string{
		transitionMsg,
	}, result.Messages...)

	result.OldRoom = oldRoom
	result.OldRoomMsg = nil
	result.RoomBroadcast = nil

	for _, member := range members {
		result.OldRoomMsg = append(
			result.OldRoomMsg,
			fmt.Sprintf("%s vanishes.", member.FirstName),
		)

		result.RoomBroadcast = append(
			result.RoomBroadcast,
			fmt.Sprintf("%s appears.", member.FirstName),
		)

		// The caster receives the normal command result.
		// Send the other group members their own room description.
		if member != player && e.sendToPlayer != nil {
			look := e.doLook(member)

			messages := append([]string{
				transitionMsg,
			}, look.Messages...)

			e.sendToPlayer(member.FirstName, messages)
		}
	}

	return result
}

func (e *GameEngine) revealRoom(player *Player, revelation bool) *CommandResult {
	result := &CommandResult{}
	roomNum := player.RoomNumber

	revealPlayer := func(p *Player) {
		revealed := false

		if revelation {
			revealed = e.breakInvisibility(p)

			// TODO: Remove disguise when implemented.
		} else if p.Invisible {
			phantom := false

			for _, effect := range p.ActiveStatEffects {
				if effect.EffectID == 248 &&
					effect.Source == EffectSourceSpell {
					phantom = true
					break
				}
			}

			if !phantom {
				p.Invisible = false
				p.RemoveStatEffect(InvisibilityEffect)
				revealed = true
			}
		}

		if !revealed {
			return
		}

		name := e.playerDisplayName(p)
		msg := name + " suddenly fades into view."

		if p == player {
			result.Messages = append(
				result.Messages,
				"You suddenly fade into view.",
			)
		} else {
			result.Messages = append(result.Messages, msg)

			e.sendToPlayer(p.FirstName, []string{
				"You suddenly fade into view.",
			})
		}

		result.RoomBroadcast = append(result.RoomBroadcast, msg)
	}

	// PLAYER
	revealPlayer(player)

	// OTHER PLAYERS
	if e.sessions != nil {
		for _, p := range e.sessions.OnlinePlayers() {
			if p == nil || p == player || p.RoomNumber != roomNum {
				continue
			}

			revealPlayer(p)
		}
	}

	// MONSTERS
	if e.monsterMgr != nil {
		e.monsterMgr.mu.Lock()

		for i := range e.monsterMgr.instances {
			inst := &e.monsterMgr.instances[i]

			if !inst.Alive || inst.RoomNumber != roomNum {
				continue
			}

			phantom := false

			for _, effect := range inst.ActiveStatEffects {
				if effect.EffectID == 248 &&
					effect.Source == EffectSourceSpell {
					phantom = true
					break
				}
			}

			revealed := false

			if revelation || !phantom {
				revealed = e.breakMonsterInvisibility(inst)
			}

			if revelation && inst.Hidden {
				inst.Hidden = false
				revealed = true
			}

			if revealed {
				if def := e.monsters[inst.DefNumber]; def != nil {
					name := FormatMonsterName(def, e.monAdjs)
					name = articleFor(name, def.Unique) + name

					msg := name + " suddenly fades into view."

					result.Messages = append(result.Messages, msg)
					result.RoomBroadcast = append(result.RoomBroadcast, msg)
				}
			}
		}

		e.monsterMgr.mu.Unlock()
	}

	return result
}
