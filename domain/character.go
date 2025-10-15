package domain

import "strings"

type Character struct{
	Character_name string `json:"character_name"`
	Class Class `json:"class"`
	Level Level `json:"level"`
	Race Race `json:"race"`
	Background string `json:"background"`
	Ability_scores map[string]int8 `json:"ability_scores"`
	Equipment Equipment `json:"equipment"`
	LearnedSpells []string `json:"learned_spells"`
    PreparedSpells []string `json:"prepared_spells"`
	SpellSlots map[int8]int8 `json:"spell_slots"`
}

func checkIfError(err *error){
	if *err != nil {
		panic(*err)
	}
}

func (c *Character) HasSkill(skill string) bool {
	for _, s := range c.Class.Skills {
		if strings.EqualFold(s, skill) {
			return true
		}
	}
	return false
}

func NewCharacter(character_name string, race_name string, class_name string, level_number int8, ability_strength int8, ability_dexterity int8, ability_constitution int8, ability_intelligence int8, ability_wisdom int8, ability_charisma int8) Character {
	class, err := AssignClass(class_name)
	checkIfError(&err)
	race, err := AssignRace(race_name)
	checkIfError(&err)
	level, err := AssignLevel(level_number)
	checkIfError(&err)
	// if (ability_charisma + ability_constitution + ability_dexterity + ability_intelligence + ability_strength + ability_wisdom > 72){
	// 	panic("The sum of ability scores is bigger than 72. ")
	// }
	return Character{
		Character_name: character_name,
		Class: class,
		Level: level,
		Race: race,
		Background: "acolyte",
		Ability_scores: map[string]int8{
			"STR": ability_strength,
			"DEX": ability_dexterity,
			"CON": ability_constitution,
			"INT": ability_intelligence,
			"WIS": ability_wisdom,
			"CHA": ability_charisma,
		},
		SpellSlots: GetSpellSlots(class_name, level_number),
	}
}