package domain

import (
	"fmt"
	"os"
)

type Equipment struct {
	Weapons map[string]string
	Armor   string
	Shield  string
}

func (character *Character) EnsureEquipment() {
	if character.Equipment.Weapons == nil {
		character.Equipment.Weapons = make(map[string]string)
	}
}

func (character *Character) EquipWeapon( weaponName string, slot string) error {
	if slot == "" {
		return fmt.Errorf("weapon equip requires a slot (e.g. main/offhand)")
	}

	character.EnsureEquipment()

	if existing, exists := character.Equipment.Weapons[slot]; exists && existing != "" {
		fmt.Printf("%s already occupied", slot)
		os.Exit(1)
	}

	character.Equipment.Weapons[slot] = weaponName
	fmt.Printf("Equipped weapon %s to %s\n", weaponName, slot)
	return nil
}

func (character *Character) EquipArmor(armorName string) {
	character.Equipment.Armor = armorName
	fmt.Printf("Equipped armor %s\n", armorName)
}

func (character *Character) EquipShield(shieldName string) {
	character.Equipment.Shield = shieldName
	fmt.Printf("Equipped shield %s\n", shieldName)
}