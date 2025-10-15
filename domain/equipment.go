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

func EnsureEquipment(character *Character) {
	if character.Equipment.Weapons == nil {
		character.Equipment.Weapons = make(map[string]string)
	}
}

func EquipWeapon(character *Character, weaponName string, slot string) error {
	if slot == "" {
		return fmt.Errorf("weapon equip requires a slot (e.g. main/offhand)")
	}

	EnsureEquipment(character)

	if existing, exists := character.Equipment.Weapons[slot]; exists && existing != "" {
		fmt.Printf("%s already occupied", slot)
		os.Exit(1)
	}

	character.Equipment.Weapons[slot] = weaponName
	fmt.Printf("Equipped weapon %s to %s\n", weaponName, slot)
	return nil
}

func EquipArmor(character *Character, armorName string) {
	EnsureEquipment(character)
	character.Equipment.Armor = armorName
	fmt.Printf("Equipped armor %s\n", armorName)
}

func EquipShield(character *Character, shieldName string) {
	EnsureEquipment(character)
	character.Equipment.Shield = shieldName
	fmt.Printf("Equipped shield %s\n", shieldName)
}