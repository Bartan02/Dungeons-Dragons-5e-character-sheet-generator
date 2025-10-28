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

func (c *Character) EnsureEquipment() {
	if c.Equipment.Weapons == nil {
		c.Equipment.Weapons = make(map[string]Weapon)
	}
}

func (c *Character) EquipWeapon(weapon Weapon, slot string) error {
	if slot == "" {
		return fmt.Errorf("weapon equip requires a slot (e.g. main/offhand)")
	}

	c.EnsureEquipment()

	if existing, exists := c.Equipment.Weapons[slot]; exists && existing.Name != "" {
		fmt.Printf("%s already occupied", slot)
		os.Exit(1)
	}

	c.Equipment.Weapons[slot] = weapon
	fmt.Printf("Equipped weapon %s to %s\n", weapon.Name, slot)
	return nil
}

func (c *Character) EquipArmor(armor Armor) {
	c.Equipment.Armor = armor
	fmt.Printf("Equipped armor %s\n", armor.Name)
}

func (c *Character) EquipShield(shieldName string) {
	c.Equipment.Shield = shieldName
	fmt.Printf("Equipped shield %s\n", shieldName)
}
