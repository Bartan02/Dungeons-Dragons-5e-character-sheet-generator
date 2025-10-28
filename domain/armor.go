package domain

import "strings"

type Armor struct {
	Name       string     `json:"name"`
	ArmorClass ArmorClass `json:"armor_class,omitempty"`
}

type ArmorClass struct {
	Base     int8 `json:"base,omitempty"`
	DexBonus bool `json:"dex_bonus,omitempty"`
}

func (c *Character) GetArmorClass() int8 {
	dexMod := c.GetAbilityModificator("DEX", true)
	ac := int8(10)

	if c.Equipment.Armor.ArmorClass != (ArmorClass{}) {
		if c.Equipment.Armor.ArmorClass.DexBonus {
			return c.Equipment.Armor.ArmorClass.Base + dexMod
		}
		return c.Equipment.Armor.ArmorClass.Base
	}

	armor := strings.ToLower(c.Equipment.Armor.Name)
	shield := strings.ToLower(c.Equipment.Shield)

	switch armor {
	case "leather armor":
		ac = 11 + dexMod
	case "padded":
		ac = 11 + dexMod
	case "studded leather":
		ac = 12 + dexMod
	case "hide":
		dexMod = checkDexMod(dexMod)
		ac = 12 + dexMod
	case "chain shirt":
		dexMod = checkDexMod(dexMod)
		ac = 13 + dexMod
	case "scale mail", "breastplate":
		dexMod = checkDexMod(dexMod)
		ac = 14 + dexMod
	case "half plate":
		dexMod = checkDexMod(dexMod)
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
		switch strings.ToLower(c.Class.Name) {
		case "barbarian":
			ac = 10 + dexMod + c.GetAbilityModificator("CON", true)
		case "monk":
			ac = 10 + dexMod + c.GetAbilityModificator("WIS", true)
		}
	}

	if shield != "" {
		ac += 2
	}

	return ac
}

func checkDexMod(dexMod int8) int8 {
	if dexMod > 2 {
		return 2
	}
	return dexMod
}
