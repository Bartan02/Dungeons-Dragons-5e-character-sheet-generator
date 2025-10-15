package main

import (
	"badamczyk/dnd/domain"
	"badamczyk/dnd/services"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func usage() {
	fmt.Printf(`Usage:
  %s create -name CHARACTER_NAME -race RACE -class CLASS -level N -str N -dex N -con N -int N -wis N -cha N
  %s view -name CHARACTER_NAME
  %s list
  %s delete -name CHARACTER_NAME
  %s equip -name CHARACTER_NAME -weapon WEAPON_NAME -slot SLOT
  %s equip -name CHARACTER_NAME -armor ARMOR_NAME
  %s equip -name CHARACTER_NAME -shield SHIELD_NAME
  %s learn-spell -name CHARACTER_NAME -spell SPELL_NAME
  %s prepare-spell -name CHARACTER_NAME -spell SPELL_NAME 
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]

	switch cmd {
	case "create":
		isFinalErrorPrompt := false
		createCmd := flag.NewFlagSet("create", flag.ExitOnError)
		name  := createCmd.String("name", "", "character name (required)")
		race  := createCmd.String("race", "", "character race (required)")
		class := createCmd.String("class", "", "character class (required)")
		level := createCmd.Int("level", 1, "character level (required)")
		str := createCmd.Int("str", 10, "strength score (required)")
		dex := createCmd.Int("dex", 10, "dexterity score (required)")
		con := createCmd.Int("con", 13, "constitution score (required)")
		intt := createCmd.Int("int", 8, "intelligence score (required)")
		wis := createCmd.Int("wis", 12, "wisdom score (required)")
		cha := createCmd.Int("cha", 15, "charisma score (required)")
		err := createCmd.Parse(os.Args[2:])
		
		if *name == "" || err != nil {
			fmt.Println("name is required")
			isFinalErrorPrompt = true
		}

		if *race == "" || err != nil {
			fmt.Println("race is required")
			isFinalErrorPrompt = true
		}

		if *class == "" || err != nil {
			fmt.Println("class is required")
			isFinalErrorPrompt = true
		}

		if isFinalErrorPrompt {
			fmt.Println("ERROR | Characted not created. Missing some arguments.")
			createCmd.Usage()
			os.Exit(2)
		}

		character := services.CreateNewCharacter(*name, *race, *class, int8(*level), int8(*str), int8(*dex), int8(*con), int8(*intt), int8(*wis), int8(*cha))

		os.MkdirAll("databases/characters", os.ModePerm)

		filePath := filepath.Join("databases/characters", character.Character_name+".json")

		if _, err := os.Stat(filePath); err == nil {
			fmt.Printf("character %q already exists", character.Character_name)
			os.Exit(2)
		}

		data, err := json.MarshalIndent(character, "", "  ")
		if err != nil {
			fmt.Println("Error when marshalling")
			os.Exit(2)
		}

		err = os.WriteFile(filePath, data, 0644)
		if err != nil {
			fmt.Println("Error writing file:", err)
			os.Exit(2)
		}
		
		fmt.Printf("saved character %s", *name)
		os.Exit(0)

	case "view":
		viewCmd := flag.NewFlagSet("view", flag.ExitOnError)
		name  := viewCmd.String("name", "", "character name (required)")
		err := viewCmd.Parse(os.Args[2:])

		if *name == "" || err != nil {
			fmt.Println("name is required")
			os.Exit(2)
		}

		filePath := filepath.Join("databases/characters/", *name+".json")

		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("character %q not found\n", *name)
			os.Exit(0)
		}

		var character domain.Character
		if err := json.Unmarshal(data, &character); err != nil {
			fmt.Println("Error when unmarshalling")
			os.Exit(2)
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
			fmt.Printf("%s: %s\n", strings.ToUpper(slot[:1]) + slot[1:], weapon)
		}
		if(len(character.Equipment.Armor) > 0){
			fmt.Printf("Armor: %s\n", character.Equipment.Armor)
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
		if services.IsSpellcaster(&character) {
			fmt.Printf("Spellcasting ability: %s\n", services.GetSpellcastingAbilityFullName(&character))
			fmt.Printf("Spell save DC: %d\n", services.GetSpellSaveDC(&character))
			fmt.Printf("Spell attack bonus: %s\n", services.GetSpellAttackBonusString(&character))
		}
		fmt.Printf("Armor class: %d\n", services.GetArmorClass(&character))
		fmt.Printf("Initiative bonus: %d\n", services.GetInitiative(&character))
		fmt.Printf("Passive perception: %d\n", services.GetPassivePerception(&character))

		os.Exit(0)

	case "list":
		dir := "databases/characters"

		entries, err := os.ReadDir(dir)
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
		os.Exit(0)

	case "delete":
		deleteCmd := flag.NewFlagSet("delete", flag.ContinueOnError)
		deleteCmd.SetOutput(os.Stdout)
		name := deleteCmd.String("name", "", "character name (required)")
		err := deleteCmd.Parse(os.Args[2:])

		if *name == "" || err != nil {
			fmt.Println("name is required")
			os.Exit(2)
		}

		filePath := filepath.Join("databases/characters/", *name+".json")
		if err := os.Remove(filePath); err != nil {
			fmt.Fprintf(os.Stdout, "character %q not found\n", *name)
			os.Exit(0)
		}

		fmt.Fprintf(os.Stdout, "deleted %s\n", *name)
		os.Exit(0)

	case "equip":
		equipCmd := flag.NewFlagSet("equip", flag.ExitOnError)
		name   := equipCmd.String("name", "", "character name (required)")
		weapon := equipCmd.String("weapon", "", "weapon name (optional)")
		armor  := equipCmd.String("armor", "", "armor name (optional)")
		shield := equipCmd.String("shield", "", "shield name (optional)")
		slot   := equipCmd.String("slot", "", "weapon slot (e.g. main/offhand)")
		err := equipCmd.Parse(os.Args[2:])

		if *name == "" || err != nil {
			fmt.Println("name is required")
			os.Exit(2)
		}

		if err := services.EquipItem(*name, *weapon, *armor, *shield, *slot); err != nil {
			fmt.Println("Error:", err)
			os.Exit(2)
		}

		os.Exit(0)

	case "learn-spell":
		learnCmd := flag.NewFlagSet("learn-spell", flag.ExitOnError)
		name := learnCmd.String("name", "", "character name (required)")
		spellName := learnCmd.String("spell", "", "spell name (required)")
		learnCmd.Parse(os.Args[2:])

		if *name == "" || *spellName == "" {
			fmt.Println("name and spell are required")
			os.Exit(2)
		}

		if err := services.ExecuteSpellAction(*name, *spellName, services.LearnAction); err != nil {
			fmt.Println("Error:", err)
			os.Exit(2)
		}

		fmt.Printf("Learned spell %s\n", *spellName)
		os.Exit(0)

	case "prepare-spell":
		prepareCmd := flag.NewFlagSet("prepare-spell", flag.ExitOnError)
		name := prepareCmd.String("name", "", "character name (required)")
		spellName := prepareCmd.String("spell", "", "spell name (required)")
		prepareCmd.Parse(os.Args[2:])

		if *name == "" || *spellName == "" {
			fmt.Println("name and spell are required")
			os.Exit(2)
		}

		if err := services.ExecuteSpellAction(*name, *spellName, services.PrepareAction); err != nil {
			fmt.Println("Error:", err)
			os.Exit(2)
		}

		fmt.Printf("Prepared spell %s\n", *spellName)
		os.Exit(0)

	default:
		usage()
		os.Exit(2)
	}
}
