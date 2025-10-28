package domain

import "fmt"
import "strings"

type Race struct {
	Name                  string
	AbilityScoresIncrease map[string]int8
}

func AssignRace(raceName string) (Race, error) {
	var name string
	abilityScoresIncrease := make(map[string]int8)
	raceName = strings.ToLower(raceName)
	switch raceName {
	case "dwarf":
		{
			name = "dwarf"
			abilityScoresIncrease["CON"] = 2
			break
		}
	case "hill dwarf":
		{
			name = "hill dwarf"
			abilityScoresIncrease["CON"] = 2
			abilityScoresIncrease["WIS"] = 1
			break
		}
	case "elf":
		{
			name = "elf"
			abilityScoresIncrease["DEX"] = 2
			break
		}
	case "high elf":
		{
			name = "high elf"
			abilityScoresIncrease["DEX"] = 2
			abilityScoresIncrease["INT"] = 1
			break
		}
	case "halfling":
		{
			name = "halfling"
			abilityScoresIncrease["DEX"] = 2
			break
		}
	case "lightfoot halfling":
		{
			name = "lightfoot halfling"
			abilityScoresIncrease["CHA"] = 1
			abilityScoresIncrease["DEX"] = 2
			break
		}
	case "human":
		{
			name = "human"
			abilityScoresIncrease["CON"] = 1
			abilityScoresIncrease["DEX"] = 1
			abilityScoresIncrease["STR"] = 1
			abilityScoresIncrease["INT"] = 1
			abilityScoresIncrease["WIS"] = 1
			abilityScoresIncrease["CHA"] = 1
			break
		}
	case "dragonborn":
		{
			name = "dragonborn"
			abilityScoresIncrease["STR"] = 2
			abilityScoresIncrease["CHA"] = 1
			break
		}
	case "gnome":
		{
			name = "gnome"
			abilityScoresIncrease["INT"] = 2
			break
		}
	case "half elf":
		{
			name = "half elf"
			abilityScoresIncrease["DEX"] = 1
			abilityScoresIncrease["STR"] = 1
			abilityScoresIncrease["CHA"] = 2
			break
		}
	case "half orc":
		{
			name = "half orc"
			abilityScoresIncrease["CON"] = 1
			abilityScoresIncrease["STR"] = 2
			break
		}
	case "tiefling":
		{
			name = "tiefling"
			abilityScoresIncrease["INT"] = 1
			abilityScoresIncrease["CHA"] = 2
			break
		}
	default:
		{
			return Race{}, fmt.Errorf("%q race does not exist! Please type existing race", raceName)
		}
	}
	return Race{
		Name:                  name,
		AbilityScoresIncrease: abilityScoresIncrease,
	}, nil
}
