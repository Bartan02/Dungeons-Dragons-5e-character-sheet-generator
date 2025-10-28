package services

import (
	"badamczyk/dnd/domain"
	"badamczyk/dnd/infrastructure"
	"fmt"
)

func EquipItem(characterName, weaponName, armorName, shieldName, slot string, useApi bool) error {
	character, err := infrastructure.LoadCharacter(characterName)
	if err != nil {
		return err
	}

	switch {
	case weaponName != "":
		weapon := domain.Weapon{Name: weaponName}
		if useApi {
			weapon, err = infrastructure.FetchWeaponFromAPI(weapon)
			if err != nil {
				return err
			}
		}
		if err := character.EquipWeapon(weapon, slot); err != nil {
			return err
		}

	case armorName != "":
		armor := domain.Armor{Name: armorName}
		if useApi {
			armor, err = infrastructure.FetchArmorFromAPI(armor)
			if err != nil {
				return err
			}
		}
		character.EquipArmor(armor)

	case shieldName != "":
		character.EquipShield(shieldName)

	default:
		return fmt.Errorf("must specify one of -weapon, -armor, or -shield")
	}

	if err := infrastructure.SaveCharacter(*character); err != nil {
		return fmt.Errorf("failed to save updated character: %w", err)
	}

	return nil
}
