package domain

import "fmt"
import "strings"

type Race struct{
	Name string
	Ability_scores_increase map[string]int8
}

func AssignRace(race_name string) (Race, error){
	var name string
	ability_scores_increase := make(map[string]int8)
	race_name = strings.ToLower(race_name)
	switch race_name {
		case "dwarf": {
			name = "dwarf"
			ability_scores_increase["CON"] = 2
			break;
		}
		case "hill dwarf": {
			name = "hill dwarf"
			ability_scores_increase["CON"] = 2
			ability_scores_increase["WIS"] = 1
			break;
		}
		case "elf": {
			name = "elf"
			ability_scores_increase["DEX"] = 2
			break;
		}
		case "high elf": {
			name = "high elf"
			ability_scores_increase["DEX"] = 2
			ability_scores_increase["INT"] = 1
			break;
		}
		case "halfling": {
			name = "halfling"
			ability_scores_increase["DEX"] = 2
			break;
		}
		case "lightfoot halfling": {
			name = "lightfoot halfling"
			ability_scores_increase["CHA"] = 1
			ability_scores_increase["DEX"] = 2
			break;
		}
		case "human": {
			name = "human"
			ability_scores_increase["CON"] = 1
			ability_scores_increase["DEX"] = 1
			ability_scores_increase["STR"] = 1
			ability_scores_increase["INT"] = 1
			ability_scores_increase["WIS"] = 1
			ability_scores_increase["CHA"] = 1
			break;
		}
		case "dragonborn": {
			name = "dragonborn"
			ability_scores_increase["STR"] = 2
			ability_scores_increase["CHA"] = 1
			break;
		}
		case "gnome": {
			name = "gnome"
			ability_scores_increase["INT"] = 2
			break;
		}
		case "half elf": {
			name = "half elf"
			ability_scores_increase["DEX"] = 1
			ability_scores_increase["STR"] = 1
			ability_scores_increase["CHA"] = 2
			break;
		}
		case "half orc": {
			name = "half orc"
			ability_scores_increase["CON"] = 1
			ability_scores_increase["STR"] = 2
			break;
		}
		case "tiefling": {
			name = "tiefling"
			ability_scores_increase["INT"] = 1
			ability_scores_increase["CHA"] = 2
			break;
		}
		default:{
			return Race{}, fmt.Errorf("%q race does not exist! Please type existing race", race_name) 
		}
	} 
	return Race{
		Name: name,
		Ability_scores_increase: ability_scores_increase,
	}, nil
}
