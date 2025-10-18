package services

import (
	"fmt"
	"badamczyk/dnd/domain"
)

func EquipItem(characterName, weaponName, armorName, shieldName, slot string, useApi bool) error {
	character, err := LoadCharacter(characterName)
	if err != nil {
		return err
	}

	if weaponName != "" {
		var weapon domain.Weapon
		weapon.Name = weaponName
		if useApi {
			weapon, err = FetchWeaponFromAPI(weapon)
			if err != nil {
				return err
			}
		} 

		if err := character.EquipWeapon(weapon, slot); err != nil {
			return err
		}
	} else if armorName != "" {
		var armor domain.Armor
		armor.Name = armorName
		if useApi {
			armor, err = FetchArmorFromAPI(armor)
			if err != nil {
				return err
			}
		}

		character.EquipArmor(armor)
	} else if shieldName != "" {
		character.EquipShield(shieldName)
	} else {
		return fmt.Errorf("must specify one of -weapon, -armor, or -shield")
	}

	if err := SaveCharacter(*character); err != nil {
		return fmt.Errorf("failed to save updated character: %w", err)
	}

	return nil
}