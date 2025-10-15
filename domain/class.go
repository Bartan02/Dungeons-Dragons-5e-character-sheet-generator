package domain

import (
	"fmt"
	"strings"
)

type Class struct{
	Name string
	Allowed_armor []string
	Allowed_weapons []string
	Allowed_tools []string
	Saving_throws []string
	Skills []string
}

func AssignClass(class_name string) (Class, error){
	var name string
	var allowed_armor, allowed_weapons, allowed_tools, saving_throws, skills []string
	class_name = strings.ToLower(class_name)
	switch class_name {
		case "barbarian": {
			name = "barbarian"
			allowed_armor = []string{"light armor", "medium armor", "shields"}
			allowed_weapons = []string{"simple weapons", "martial weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"STR", "CON"}
			skills = []string{"animal handling", "athletics", "insight", "religion"}
			break;
		}
		case "bard": {
			name = "bard"
			allowed_armor = []string{"light armor"}
			allowed_weapons = []string{"simple weapons", "hand crossbows", "longswords", "rapiers", "shortswords"}
			allowed_tools = []string{}
			saving_throws = []string{"DEX", "CHA"}
			skills = []string{"acrobatics", "animal handling", "arcana", "athletics", "deception", "history", "insight", "intimidation", "investigation", "medicine", "nature", "perception", "performance", "persuasion", "religion", "sleight of hand", "stealth", "survival"}
			break;
		}
		case "cleric": {
			name = "cleric"
			allowed_armor = []string{"light armor", "medium armor", "shields"}
			allowed_weapons = []string{"simple weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"WIS", "CHA"}
			skills = []string{"history", "insight", "insight", "religion"}
			break;
		}
		case "druid": {
			name = "druid"
			allowed_armor = []string{"light armor", "medium armor", "shields"}
			allowed_weapons = []string{"lubs", "daggers", "darts", "javelins",	"maces", "quarterstaffs", "scimitars", "sickles", "slings", "spears"}
			allowed_tools = []string{"herbalism	kit"}
			saving_throws = []string{"INT", "WIS"}
			skills = []string{"arcana", "animal handling", "insight", "medicine", "nature", "perception", "religion", "survival"}
			break;
		}
		case "fighter": {
			name = "fighter"
			allowed_armor = []string{"all armor", "shields"}
			allowed_weapons = []string{"simple weapons", "martial weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"STR", "CON"}
			skills = []string{"acrobatics", "animal handling", "insight", "religion"}
			break;
		}
		case "monk": {
			name = "monk"
			allowed_armor = []string{}
			allowed_weapons = []string{"simple weapons", "shortswords"}
			allowed_tools = []string{}
			saving_throws = []string{"STR", "DEX"}
			skills = []string{"acrobatics", "athletics", "insight", "religion"}
			break;
		}
		case "paladin": {
			name = "paladin"
			allowed_armor = []string{"all armor", "shields"}
			allowed_weapons = []string{"simple weapons", "martial weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"WIS", "CHA"}
			skills = []string{"athletics", "insight", "insight", "religion"}
			break;
		}
		case "ranger": {
			name = "ranger"
			allowed_armor = []string{"light armor", "medium armor", "shields"}
			allowed_weapons = []string{"simple weapons", "martial weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"STR", "DEX"}
			skills = []string{"animal handling", "athletics", "insight", "investigation", "nature", "perception", "stealth", "survival"}
			break;
		}
		case "rogue": {
			name = "rogue"
			allowed_armor = []string{"light armor"}
			allowed_weapons = []string{"simple weapons", "hand crossbows", "longswords", "rapiers", "shortswords"}
			allowed_tools = []string{"thieves’ tools"}
			saving_throws = []string{"DEX", "INT"}
			skills = []string{"acrobatics", "athletics", "deception", "insight", "insight", "religion"}
			break;
		}
		case "sorcerer": {
			name = "sorcerer"
			allowed_armor = []string{}
			allowed_weapons = []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"}
			allowed_tools = []string{}
			saving_throws = []string{"CON", "CHA"}
			skills = []string{"arcana", "deception", "insight", "intimidation", "persuasion", "religion",}
			break;
		}
		case "warlock": {
			name = "warlock"
			allowed_armor = []string{"light armor"}
			allowed_weapons = []string{"simple weapons"}
			allowed_tools = []string{}
			saving_throws = []string{"WIS", "CHA"}
			skills = []string{"arcana", "deception", "insight", "religion"}
			break;
		}
		case "wizard": {
			name = "wizard"
			allowed_armor = []string{}
			allowed_weapons = []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"}
			allowed_tools = []string{}
			saving_throws = []string{"INT", "WIS"}
			skills = []string{"arcana", "history", "insight", "religion",}
			break;
		}
		default:{
			return Class{}, fmt.Errorf("%q class does not exist! Please type existing class", class_name) 
		}
	} 
	return Class{
		Name: name,
		Allowed_armor: allowed_armor,
		Allowed_weapons: allowed_weapons,
		Allowed_tools: allowed_tools,
		Saving_throws: saving_throws,
		Skills: skills,
	}, nil
}