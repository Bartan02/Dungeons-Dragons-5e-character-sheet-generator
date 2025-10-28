package main

import (
	"badamczyk/dnd/services"
	"flag"
	"fmt"
	"os"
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

func requireFields(fields map[string]string) bool {
	for key, value := range fields {
		if value == "" {
			fmt.Printf("%s is required\n", key)
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	cmd := os.Args[1]
	switch cmd {

	case "create":
		createCmd := flag.NewFlagSet("create", flag.ExitOnError)
		name := createCmd.String("name", "", "character name")
		race := createCmd.String("race", "", "character race")
		class := createCmd.String("class", "", "character class")
		level := createCmd.Int("level", 1, "level")
		str := createCmd.Int("str", 10, "strength")
		dex := createCmd.Int("dex", 10, "dexterity")
		con := createCmd.Int("con", 13, "constitution")
		intt := createCmd.Int("int", 8, "intelligence")
		wis := createCmd.Int("wis", 12, "wisdom")
		cha := createCmd.Int("cha", 15, "charisma")
		createCmd.Parse(os.Args[2:])

		if !requireFields(map[string]string{
			"name":  *name,
			"race":  *race,
			"class": *class,
		}) {
			fmt.Println("ERROR | Character not created. Missing required arguments.")
			createCmd.Usage()
			os.Exit(2)
		}

		services.CreateNewCharacter(*name, *race, *class,
			int8(*level), int8(*str), int8(*dex), int8(*con),
			int8(*intt), int8(*wis), int8(*cha))
		os.Exit(0)

	case "view":
		viewCmd := flag.NewFlagSet("view", flag.ExitOnError)
		name := viewCmd.String("name", "", "character name")
		viewCmd.Parse(os.Args[2:])

		if !requireFields(map[string]string{"name": *name}) {
			os.Exit(2)
		}

		services.ViewCharacter(*name)
		os.Exit(0)

	case "list":
		services.ListCharacters()
		os.Exit(0)

	case "delete":
		deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		name := deleteCmd.String("name", "", "character name")
		deleteCmd.Parse(os.Args[2:])

		if !requireFields(map[string]string{"name": *name}) {
			os.Exit(2)
		}

		services.DeleteCharacter(*name)
		os.Exit(0)

	case "equip":
		equipCmd := flag.NewFlagSet("equip", flag.ExitOnError)
		name := equipCmd.String("name", "", "character name")
		weapon := equipCmd.String("weapon", "", "weapon")
		armor := equipCmd.String("armor", "", "armor")
		shield := equipCmd.String("shield", "", "shield")
		slot := equipCmd.String("slot", "", "slot (main/offhand)")
		useAPI := equipCmd.Bool("api", false, "use D&D API")
		equipCmd.Parse(os.Args[2:])

		if !requireFields(map[string]string{"name": *name}) {
			os.Exit(2)
		}

		if err := services.EquipItem(*name, *weapon, *armor, *shield, *slot, *useAPI); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		os.Exit(0)

	case "learn-spell", "prepare-spell":
		cmdSet := flag.NewFlagSet(cmd, flag.ExitOnError)
		name := cmdSet.String("name", "", "character name")
		spellName := cmdSet.String("spell", "", "spell name")
		useAPI := cmdSet.Bool("api", false, "use D&D API")
		cmdSet.Parse(os.Args[2:])

		if !requireFields(map[string]string{"name": *name, "spell": *spellName}) {
			os.Exit(2)
		}

		action := services.LearnAction
		if cmd == "prepare-spell" {
			action = services.PrepareAction
		}

		if err := services.ExecuteSpellAction(*name, *spellName, action, *useAPI); err != nil {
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
