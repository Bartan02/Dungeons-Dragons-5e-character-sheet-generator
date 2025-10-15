package services

import (
	"fmt"
)

func EquipItem(name, weapon, armor, shield, slot string) error {
	character, err := LoadCharacter(name)
	if err != nil {
		return err
	}

	if weapon != "" {
		if err := character.EquipWeapon(weapon, slot); err != nil {
			return err
		}
	} else if armor != "" {
		character.EquipArmor(armor)
	} else if shield != "" {
		character.EquipShield(shield)
	} else {
		return fmt.Errorf("must specify one of -weapon, -armor, or -shield")
	}

	if err := SaveCharacter(*character); err != nil {
		return fmt.Errorf("failed to save updated character: %w", err)
	}

	return nil
}