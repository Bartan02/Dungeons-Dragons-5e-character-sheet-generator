package domain

import (
	"fmt"
	"strings"
)

type Character struct {
	CharacterName  string          `json:"character_name"`
	Class          Class           `json:"class"`
	Level          Level           `json:"level"`
	Race           Race            `json:"race"`
	Background     string          `json:"background"`
	AbilityScores  map[string]int8 `json:"ability_scores"`
	Equipment      Equipment       `json:"equipment"`
	LearnedSpells  []string        `json:"learned_spells"`
	PreparedSpells []string        `json:"prepared_spells"`
	SpellSlots     map[int8]int8   `json:"spell_slots"`
	HitPoints      int8            `json:"hit_points"`
}

func NewCharacter(characterName string, raceName string, className string, levelNumber int8, abilityStrength int8, abilityDexterity int8, abilityConstitution int8, abilityIntelligence int8, abilityWisdom int8, abilityCharisma int8) Character {
	class, err := AssignClass(className)
	checkIfError(&err)
	race, err := AssignRace(raceName)
	checkIfError(&err)
	level, err := AssignLevel(levelNumber)
	checkIfError(&err)
	newCharacter := Character{
		CharacterName: characterName,
		Class:         class,
		Level:         level,
		Race:          race,
		Background:    "acolyte",
		AbilityScores: map[string]int8{
			"STR": abilityStrength,
			"DEX": abilityDexterity,
			"CON": abilityConstitution,
			"INT": abilityIntelligence,
			"WIS": abilityWisdom,
			"CHA": abilityCharisma,
		},
		SpellSlots: GetSpellSlots(className, levelNumber),
	}
	newCharacter.HitPoints = newCharacter.GetHitPoints()
	return newCharacter
}

func (c *Character) GetInitiative() int8 {
	return c.GetAbilityModificator("DEX", true)
}

func (c *Character) GetPassivePerception() int8 {
	wisMod := c.GetAbilityModificator("WIS", true)
	profBonus := c.Level.GetProficiencyBonus()
	if c.Class.HasSkill("perception") {
		return 10 + wisMod + profBonus
	}
	return 10 + wisMod
}

func (c *Character) GetSpellcastingAbilityFullName() string {
	switch strings.ToLower(c.Class.Name) {
	case "wizard":
		return "intelligence"
	case "cleric", "druid":
		return "wisdom"
	case "sorcerer", "warlock", "bard":
		return "charisma"
	default:
		return ""
	}
}

func (c *Character) GetSpellcastingAbility() string {
	switch strings.ToLower(c.Class.Name) {
	case "wizard":
		return "INT"
	case "cleric", "druid":
		return "WIS"
	case "sorcerer", "warlock", "bard":
		return "CHA"
	default:
		return ""
	}
}

func (c *Character) GetSpellSaveDC() int8 {
	ability := c.GetSpellcastingAbility()
	if ability == "" {
		return 0
	}
	return 8 + c.Level.GetProficiencyBonus() + c.GetAbilityModificator(ability, true)
}

func (c *Character) GetSpellAttackBonusString() string {
	ability := c.GetSpellcastingAbility()
	if ability == "" {
		return "+0"
	}
	value := c.Level.GetProficiencyBonus() + c.GetAbilityModificator(ability, true)
	if value >= 0 {
		return fmt.Sprintf("+%d", value)
	}
	return fmt.Sprint(value)
}

func (c *Character) GetHitPoints() int8 {
	con := c.GetAbilityModificator("CON", false)

	hitDie := int8(0)
	fixed := int8(0)

	switch strings.ToLower(c.Class.Name) {
	case "barbarian":
		hitDie, fixed = 12, 7
		break
	case "fighter", "paladin", "ranger":
		hitDie, fixed = 10, 6
		break
	case "bard", "cleric", "druid", "monk", "rogue", "warlock":
		hitDie, fixed = 8, 5
		break
	case "sorcerer", "wizard":
		hitDie, fixed = 6, 4
		break
	default:
		hitDie, fixed = 8, 5
	}

	hp := hitDie + con
	if c.Level.Level > 1 {
		hp += (c.Level.Level - 1) * (fixed + con)
	}
	return hp
}

func checkIfError(err *error) {
	if *err != nil {
		panic(*err)
	}
}
