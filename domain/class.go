package domain

import (
	"fmt"
	"strings"
)

type Class struct {
	Name           string
	AllowedArmor   []string
	AllowedWeapons []string
	AllowedTools   []string
	SavingThrows   []string
	Skills         []string
}

func AssignClass(className string) (Class, error) {
	var name string
	var allowedArmor, allowedWeapons, allowedTools, savingThrows, skills []string
	className = strings.ToLower(className)
	switch className {
	case "barbarian":
		{
			name = "barbarian"
			allowedArmor = []string{"light armor", "medium armor", "shields"}
			allowedWeapons = []string{"simple weapons", "martial weapons"}
			allowedTools = []string{}
			savingThrows = []string{"STR", "CON"}
			skills = []string{"animal handling", "athletics", "insight", "religion"}
			break
		}
	case "bard":
		{
			name = "bard"
			allowedArmor = []string{"light armor"}
			allowedWeapons = []string{"simple weapons", "hand crossbows", "longswords", "rapiers", "shortswords"}
			allowedTools = []string{}
			savingThrows = []string{"DEX", "CHA"}
			skills = []string{"acrobatics", "animal handling", "arcana", "athletics", "deception", "history", "insight", "intimidation", "investigation", "medicine", "nature", "perception", "performance", "persuasion", "religion", "sleight of hand", "stealth", "survival"}
			break
		}
	case "cleric":
		{
			name = "cleric"
			allowedArmor = []string{"light armor", "medium armor", "shields"}
			allowedWeapons = []string{"simple weapons"}
			allowedTools = []string{}
			savingThrows = []string{"WIS", "CHA"}
			skills = []string{"history", "insight", "insight", "religion"}
			break
		}
	case "druid":
		{
			name = "druid"
			allowedArmor = []string{"light armor", "medium armor", "shields"}
			allowedWeapons = []string{"lubs", "daggers", "darts", "javelins", "maces", "quarterstaffs", "scimitars", "sickles", "slings", "spears"}
			allowedTools = []string{"herbalism	kit"}
			savingThrows = []string{"INT", "WIS"}
			skills = []string{"arcana", "animal handling", "insight", "medicine", "nature", "perception", "religion", "survival"}
			break
		}
	case "fighter":
		{
			name = "fighter"
			allowedArmor = []string{"all armor", "shields"}
			allowedWeapons = []string{"simple weapons", "martial weapons"}
			allowedTools = []string{}
			savingThrows = []string{"STR", "CON"}
			skills = []string{"acrobatics", "animal handling", "insight", "religion"}
			break
		}
	case "monk":
		{
			name = "monk"
			allowedArmor = []string{}
			allowedWeapons = []string{"simple weapons", "shortswords"}
			allowedTools = []string{}
			savingThrows = []string{"STR", "DEX"}
			skills = []string{"acrobatics", "athletics", "insight", "religion"}
			break
		}
	case "paladin":
		{
			name = "paladin"
			allowedArmor = []string{"all armor", "shields"}
			allowedWeapons = []string{"simple weapons", "martial weapons"}
			allowedTools = []string{}
			savingThrows = []string{"WIS", "CHA"}
			skills = []string{"athletics", "insight", "insight", "religion"}
			break
		}
	case "ranger":
		{
			name = "ranger"
			allowedArmor = []string{"light armor", "medium armor", "shields"}
			allowedWeapons = []string{"simple weapons", "martial weapons"}
			allowedTools = []string{}
			savingThrows = []string{"STR", "DEX"}
			skills = []string{"animal handling", "athletics", "insight", "investigation", "nature", "perception", "stealth", "survival"}
			break
		}
	case "rogue":
		{
			name = "rogue"
			allowedArmor = []string{"light armor"}
			allowedWeapons = []string{"simple weapons", "hand crossbows", "longswords", "rapiers", "shortswords"}
			allowedTools = []string{"thieves’ tools"}
			savingThrows = []string{"DEX", "INT"}
			skills = []string{"acrobatics", "athletics", "deception", "insight", "insight", "religion"}
			break
		}
	case "sorcerer":
		{
			name = "sorcerer"
			allowedArmor = []string{}
			allowedWeapons = []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"}
			allowedTools = []string{}
			savingThrows = []string{"CON", "CHA"}
			skills = []string{"arcana", "deception", "insight", "intimidation", "persuasion", "religion"}
			break
		}
	case "warlock":
		{
			name = "warlock"
			allowedArmor = []string{"light armor"}
			allowedWeapons = []string{"simple weapons"}
			allowedTools = []string{}
			savingThrows = []string{"WIS", "CHA"}
			skills = []string{"arcana", "deception", "insight", "religion"}
			break
		}
	case "wizard":
		{
			name = "wizard"
			allowedArmor = []string{}
			allowedWeapons = []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"}
			allowedTools = []string{}
			savingThrows = []string{"INT", "WIS"}
			skills = []string{"arcana", "history", "insight", "religion"}
			break
		}
	default:
		{
			return Class{}, fmt.Errorf("%q class does not exist! Please type existing class", className)
		}
	}
	return Class{
		Name:           name,
		AllowedArmor:   allowedArmor,
		AllowedWeapons: allowedWeapons,
		AllowedTools:   allowedTools,
		SavingThrows:   savingThrows,
		Skills:         skills,
	}, nil
}

func (c *Class) IsSpellcaster() bool {
	class := strings.ToLower(c.Name)
	return class == "wizard" || class == "sorcerer" || class == "cleric" || class == "druid" || class == "bard" || class == "warlock"
}

func (c *Class) HasSkill(skill string) bool {
	for _, s := range c.Skills {
		if strings.EqualFold(s, skill) {
			return true
		}
	}
	return false
}
