package services

import (
	"strings"
	"badamczyk/dnd/domain"
)

func GetArmorClass(character *domain.Character) int8 {
	dexMod := character.GetAbilityModificator("DEX")
	ac := int8(10)

	armor := strings.ToLower(character.Equipment.Armor)
	shield := strings.ToLower(character.Equipment.Shield)

	switch armor {
	case "leather armor":
		ac = 11 + dexMod
	case "padded":
		ac = 11 + dexMod
	case "studded leather":
		ac = 12 + dexMod
	case "hide":
		if dexMod > 2 {
			dexMod = 2
		}
		ac = 12 + dexMod
	case "chain shirt":
		if dexMod > 2 {
			dexMod = 2
		}
		ac = 13 + dexMod
	case "scale mail":
		if dexMod > 2 {
			dexMod = 2
		}
		ac = 14 + dexMod
	case "breastplate":
		if dexMod > 2 {
			dexMod = 2
		}
		ac = 14 + dexMod
	case "half plate":
		if dexMod > 2 {
			dexMod = 2
		}
		ac = 15 + dexMod
	case "ring mail":
		ac = 14
	case "chain mail":
		ac = 16
	case "splint":
		ac = 17
	case "plate armor":
		ac = 18
	default: // unarmored
		ac = 10 + dexMod

		switch strings.ToLower(character.Class.Name) {
		case "barbarian":
			ac = 10 + dexMod + character.GetAbilityModificator("CON")
		case "monk":
			ac = 10 + dexMod + character.GetAbilityModificator("WIS")
		}
	}

	if shield != "" {
		ac += 2
	}

	return ac
}

func GetInitiative(character *domain.Character) int8 {
	return character.GetAbilityModificator("DEX")
}

func GetPassivePerception(character *domain.Character) int8 {
	wisMod := character.GetAbilityModificator("WIS")
	profBonus := character.Level.GetProficiencyBonus()
	if character.HasSkill("perception") {
		return 10 + wisMod + profBonus
	}
	return 10 + wisMod
}