package domain

import "strings"

type ArmorClass struct {
	Base int8 `json:"base,omitempty"`
	DexBonus bool `json:"dex_bonus,omitempty"`
}

type Armor struct {
	Name string `json:"name"`
	ArmorClass ArmorClass `json:"armor_class,omitempty"`
}

func (character *Character) GetArmorClass() int8 {
	dexMod := character.GetAbilityModificator("DEX")
	ac := int8(10)

	if character.Equipment.Armor.ArmorClass != (ArmorClass{}) {
		if character.Equipment.Armor.ArmorClass.DexBonus {
			return character.Equipment.Armor.ArmorClass.Base + dexMod
		}
		return character.Equipment.Armor.ArmorClass.Base
	}

	armor := strings.ToLower(character.Equipment.Armor.Name)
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