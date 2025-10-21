package main

import (
	"flag"
	"fmt"
	"os"
	"badamczyk/dnd/services"
)

func usage() {
	fmt.Printf(`Usage:
  %s create -name CHARACTER_NAME -race RACE -class CLASS -level N -str N -dex N -con N -int N -wis N -cha N
  %s view -name CHARACTER_NAME
  %s list
  %s delete -name CHARACTER_NAME
  %s equip -name CHARACTER_NAME -weapon WEAPON_NAME -slot SLOT -api (optional)
  %s equip -name CHARACTER_NAME -armor ARMOR_NAME -api (optional)
  %s equip -name CHARACTER_NAME -shield SHIELD_NAME
  %s learn-spell -name CHARACTER_NAME -spell SPELL_NAME -api (optional)
  %s prepare-spell -name CHARACTER_NAME -spell SPELL_NAME -api (optional)
  %s serve
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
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

		services.CreateNewCharacter(*name, *race, *class, int8(*level), int8(*str), int8(*dex), int8(*con), int8(*intt), int8(*wis), int8(*cha))
		
		os.Exit(0)

	case "view":
		viewCmd := flag.NewFlagSet("view", flag.ExitOnError)
		name  := viewCmd.String("name", "", "character name (required)")
		err := viewCmd.Parse(os.Args[2:])

		if *name == "" || err != nil {
			fmt.Println("name is required")
			os.Exit(2)
		}

		services.ViewCharacter(*name)

		os.Exit(0)

	case "list":
		
		services.ListCharacters()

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

		services.DeleteCharacter(*name)

		os.Exit(0)

	case "equip":
		equipCmd := flag.NewFlagSet("equip", flag.ExitOnError)
		name   := equipCmd.String("name", "", "character name (required)")
		weapon := equipCmd.String("weapon", "", "weapon name (optional)")
		armor  := equipCmd.String("armor", "", "armor name (optional)")
		shield := equipCmd.String("shield", "", "shield name (optional)")
		slot   := equipCmd.String("slot", "", "weapon slot (e.g. main/offhand)")
		useAPI := equipCmd.Bool("api", false, "fetch item details from D&D API")
		err := equipCmd.Parse(os.Args[2:])

		if *name == "" || err != nil {
			fmt.Println("name is required")
			os.Exit(2)
		}

		if err := services.EquipItem(*name, *weapon, *armor, *shield, *slot, *useAPI); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

		os.Exit(0)

	case "learn-spell":
		learnCmd := flag.NewFlagSet("learn-spell", flag.ExitOnError)
		name := learnCmd.String("name", "", "character name (required)")
		spellName := learnCmd.String("spell", "", "spell name (required)")
		useAPI := learnCmd.Bool("api", false, "fetch item details from D&D API")
		learnCmd.Parse(os.Args[2:])

		if *name == "" || *spellName == "" {
			fmt.Println("name and spell are required")
			os.Exit(2)
		}

		if err := services.ExecuteSpellAction(*name, *spellName, services.LearnAction, *useAPI); err != nil {
			fmt.Println("Error:", err)
			os.Exit(2)
		}

		os.Exit(0)

	case "prepare-spell":
		prepareCmd := flag.NewFlagSet("prepare-spell", flag.ExitOnError)
		name := prepareCmd.String("name", "", "character name (required)")
		spellName := prepareCmd.String("spell", "", "spell name (required)")
		useAPI := prepareCmd.Bool("api", false, "fetch item details from D&D API")
		prepareCmd.Parse(os.Args[2:])

		if *name == "" || *spellName == "" {
			fmt.Println("name and spell are required")
			os.Exit(2)
		}

		if err := services.ExecuteSpellAction(*name, *spellName, services.PrepareAction, *useAPI); err != nil {
			fmt.Println("Error:", err)
			os.Exit(2)
		}
	
		os.Exit(0)
	case "serve":
		services.ServeBackend()

	default:
		usage()
		os.Exit(2)
	}
}
