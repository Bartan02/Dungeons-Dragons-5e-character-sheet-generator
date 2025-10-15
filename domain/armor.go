package domain

import "strings"

func (c *Character) GetArmorClass() int8 {
	dexMod := c.GetAbilityModificator("DEX")
	ac := int8(10)

	armor := strings.ToLower(c.Equipment.Armor)
	shield := strings.ToLower(c.Equipment.Shield)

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
	}

	if shield != "" {
		ac += 2
	}

	return ac
}