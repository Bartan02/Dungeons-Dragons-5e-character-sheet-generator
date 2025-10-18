package domain

import (
	"fmt"
	"os"
)

type Equipment struct {
	Weapons map[string]Weapon
	Armor   Armor
	Shield  string
}

func (character *Character) EnsureEquipment() {
	if character.Equipment.Weapons == nil {
		character.Equipment.Weapons = make(map[string]Weapon)
	}
}

func (character *Character) EquipWeapon( weapon Weapon, slot string) error {
	if slot == "" {
		return fmt.Errorf("weapon equip requires a slot (e.g. main/offhand)")
	}

	character.EnsureEquipment()

	if existing, exists := character.Equipment.Weapons[slot]; exists && existing.Name != "" {
		fmt.Printf("%s already occupied", slot)
		os.Exit(1)
	}

	character.Equipment.Weapons[slot] = weapon
	fmt.Printf("Equipped weapon %s to %s\n", weapon.Name, slot)
	return nil
}

func (character *Character) EquipArmor(armor Armor) {
	character.Equipment.Armor = armor
	fmt.Printf("Equipped armor %s\n", armor.Name)
}

func (character *Character) EquipShield(shieldName string) {
	character.Equipment.Shield = shieldName
	fmt.Printf("Equipped shield %s\n", shieldName)
}