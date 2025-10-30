package services

import (
	"badamczyk/dnd/domain"
	"badamczyk/dnd/infrastructure"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateNewCharacter(name string, race string, class string, level int8, str int8, dex int8, con int8, intt int8, wis int8, cha int8) {
	infrastructure.CheckCharacterDir()
	_, err := infrastructure.LoadCharacter(name)
	if err == nil {
		fmt.Printf("Character %s already exists!\n", err)
		os.Exit(1)
	}
	newCharacter := domain.NewCharacter(name, race, class, level, str, dex, con, intt, wis, cha)
	infrastructure.SaveCharacter(newCharacter)
	fmt.Printf("saved character %s", name)
}

func ViewCharacter(name string) {
	character, err := infrastructure.LoadCharacter(name)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("Name: %s\n", character.CharacterName)
	fmt.Printf("Class: %s\n", character.Class.Name)
	fmt.Printf("Race: %s\n", character.Race.Name)
	fmt.Printf("Background: %s\n", character.Background)
	fmt.Printf("Level: %d\n", character.Level.Level)
	fmt.Println("Ability scores:")
	fmt.Printf("  STR: %d (%s)\n", character.GetAbilityScore("STR", true), character.GetAbilityModificatorString("STR", true))
	fmt.Printf("  DEX: %d (%s)\n", character.GetAbilityScore("DEX", true), character.GetAbilityModificatorString("DEX", true))
	fmt.Printf("  CON: %d (%s)\n", character.GetAbilityScore("CON", true), character.GetAbilityModificatorString("CON", true))
	fmt.Printf("  INT: %d (%s)\n", character.GetAbilityScore("INT", true), character.GetAbilityModificatorString("INT", true))
	fmt.Printf("  WIS: %d (%s)\n", character.GetAbilityScore("WIS", true), character.GetAbilityModificatorString("WIS", true))
	fmt.Printf("  CHA: %d (%s)\n", character.GetAbilityScore("CHA", true), character.GetAbilityModificatorString("CHA", true))
	fmt.Printf("Proficiency bonus: %s\n", character.Level.GetProficiencyBonusString())
	allSkills := strings.Join(character.Class.Skills[:], ", ")
	fmt.Printf("Skill proficiencies: %s\n", allSkills)
	for slot, weapon := range character.Equipment.Weapons {
		fmt.Printf("%s: %s\n", strings.ToUpper(slot[:1])+slot[1:], weapon.Name)
	}
	if len(character.Equipment.Armor.Name) > 0 {
		fmt.Printf("Armor: %s\n", character.Equipment.Armor.Name)
	}
	if len(character.Equipment.Shield) > 0 {
		fmt.Printf("Shield: %s\n", character.Equipment.Shield)
	}
	if len(character.SpellSlots) > 0 && !(len(character.SpellSlots) == 1 && character.SpellSlots[0] == 0) {
		fmt.Println("Spell slots:")
		for i := int8(0); i <= 9; i++ {
			if slots, ok := character.SpellSlots[i]; ok {
				fmt.Printf("  Level %d: %d\n", i, slots)
			}
		}
	}
	if character.Class.IsSpellcaster() {
		fmt.Printf("Spellcasting ability: %s\n", character.GetSpellcastingAbilityFullName())
		fmt.Printf("Spell save DC: %d\n", character.GetSpellSaveDC())
		fmt.Printf("Spell attack bonus: %s\n", character.GetSpellAttackBonusString())
	}
	fmt.Printf("Armor class: %d\n", character.GetArmorClass())
	fmt.Printf("Initiative bonus: %d\n", character.GetInitiative())
	fmt.Printf("Passive perception: %d\n", character.GetPassivePerception())
	fmt.Printf("Hit Points: %d\n", character.GetHitPoints())
}

func ListCharacters() {
	entries, err := infrastructure.LoadCharacters()
	if err != nil {
		fmt.Printf("Error reading characters directory: %v\n", err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Println("No characters found.")
		return
	}

	fmt.Println("Saved characters:")
	for _, entry := range entries {
		name := entry.CharacterName
		if filepath.Ext(name) == ".json" {
			fmt.Println(" -", name[:len(name)-len(".json")])
		}
	}
}

func DeleteCharacter(name string) {
	infrastructure.DeleteCharacter(name)
}
