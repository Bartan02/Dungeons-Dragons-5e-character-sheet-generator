package services

import (
	"badamczyk/dnd/domain"
	"fmt"
)

func EquipItem(name, weapon, armor, shield, slot string) error {
	character, err := LoadCharacter(name)
	if err != nil {
		return err
	}

	if weapon != "" {
		if err := domain.EquipWeapon(character, weapon, slot); err != nil {
			return err
		}
	} else if armor != "" {
		domain.EquipArmor(character, armor)
	} else if shield != "" {
		domain.EquipShield(character, shield)
	} else {
		return fmt.Errorf("must specify one of -weapon, -armor, or -shield")
	}

	if err := SaveCharacter(*character); err != nil {
		return fmt.Errorf("failed to save updated character: %w", err)
	}

	return nil
}