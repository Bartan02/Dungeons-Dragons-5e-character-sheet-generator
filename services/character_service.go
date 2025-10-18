package services

import (
	"badamczyk/dnd/domain"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateNewCharacter(name string, race string, class string, level int8, str int8, dex int8, con int8, intt int8, wis int8, cha int8) {
	dir := "infrastructure/characters"
    os.MkdirAll(dir, os.ModePerm)
    filename := fmt.Sprintf("%s/%s.json", dir, name)
    if _, err := os.Stat(filename); err == nil {
        fmt.Printf("Character %s already exists!\n", name)
        os.Exit(1)
    } else if !os.IsNotExist(err) {
        fmt.Printf("Error checking character: %v\n", err)
        os.Exit(1)
    }
	newCharacter := domain.NewCharacter(name, race, class, level, str, dex, con, intt, wis, cha)
	SaveCharacter(newCharacter)
	fmt.Printf("saved character %s", name)
}

func ViewCharacter(name string) {
	character, err := LoadCharacter(name)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("Name: %s\n", character.Character_name)
	fmt.Printf("Class: %s\n", character.Class.Name)
	fmt.Printf("Race: %s\n", character.Race.Name)
	fmt.Printf("Background: %s\n", character.Background)
	fmt.Printf("Level: %d\n", character.Level.Level)
	fmt.Println("Ability scores:")
	fmt.Printf("  STR: %d (%s)\n", character.GetAbilityScore("STR"),  character.GetAbilityModificatorString("STR"))
	fmt.Printf("  DEX: %d (%s)\n", character.GetAbilityScore("DEX"),  character.GetAbilityModificatorString("DEX"))
	fmt.Printf("  CON: %d (%s)\n", character.GetAbilityScore("CON"),  character.GetAbilityModificatorString("CON"))
	fmt.Printf("  INT: %d (%s)\n", character.GetAbilityScore("INT"),  character.GetAbilityModificatorString("INT"))
	fmt.Printf("  WIS: %d (%s)\n", character.GetAbilityScore("WIS"),  character.GetAbilityModificatorString("WIS"))
	fmt.Printf("  CHA: %d (%s)\n", character.GetAbilityScore("CHA"),  character.GetAbilityModificatorString("CHA"))
	fmt.Printf("Proficiency bonus: %s\n", character.Level.GetProficiencyBonusString())
	allSkills := strings.Join(character.Class.Skills[:], ", ")
	fmt.Printf("Skill proficiencies: %s\n", allSkills)
	for slot, weapon := range character.Equipment.Weapons {
		fmt.Printf("%s: %s\n", strings.ToUpper(slot[:1]) + slot[1:], weapon.Name)
	}
	if(len(character.Equipment.Armor.Name) > 0){
		fmt.Printf("Armor: %s\n", character.Equipment.Armor.Name)
	}
	if(len(character.Equipment.Shield) > 0){
		fmt.Printf("Shield: %s\n", character.Equipment.Shield)
	}
	if len(character.SpellSlots) > 0 && !(len(character.SpellSlots) == 1 && character.SpellSlots[0] == 0) {
		fmt.Println("Spell slots:")
		for i := int8(0); i <= 9; i++ {
			if slots, ok := character.SpellSlots[int8(i)]; ok {
				fmt.Printf("  Level %d: %d\n", i, slots)
			}
		}
	}
	if IsSpellcaster(character) {
		fmt.Printf("Spellcasting ability: %s\n", GetSpellcastingAbilityFullName(character))
		fmt.Printf("Spell save DC: %d\n", GetSpellSaveDC(character))
		fmt.Printf("Spell attack bonus: %s\n", GetSpellAttackBonusString(character))
	}
	fmt.Printf("Armor class: %d\n", character.GetArmorClass())
	fmt.Printf("Initiative bonus: %d\n", character.GetInitiative())
	fmt.Printf("Passive perception: %d\n", character.GetPassivePerception())
}

func LoadCharacter(name string) (*domain.Character, error) {
	filePath := filepath.Join("infrastructure/characters", name+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("character %q not found", name)
	}

	var character domain.Character
	if err := json.Unmarshal(data, &character); err != nil {
		return nil, fmt.Errorf("error unmarshalling character %q: %w", name, err)
	}
	return &character, nil
}

func SaveCharacter(character domain.Character) error {
	filePath := filepath.Join("infrastructure/characters", character.Character_name+".json")
	data, err := json.MarshalIndent(character, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling character: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}

func ListCharacters() {
	entries, err := os.ReadDir("infrastructure/characters")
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
		if !entry.IsDir() {
			name := entry.Name()
			if filepath.Ext(name) == ".json" {
				fmt.Println(" -", name[:len(name)-len(".json")])
			}
		}
	}
}

func DeleteCharacter(name string) {
	filePath := filepath.Join("infrastructure/characters/", name+".json")
	if err := os.Remove(filePath); err != nil {
		fmt.Fprintf(os.Stdout, "character %q not found\n", name)
		os.Exit(0)
	}

	fmt.Fprintf(os.Stdout, "deleted %s\n", name)
}