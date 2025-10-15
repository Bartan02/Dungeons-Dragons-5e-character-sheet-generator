package services

import (
	"badamczyk/dnd/domain"
	"fmt"
	"os"
	"strings"
)

type ActionType int

const (
	LearnAction ActionType = iota
	PrepareAction
)

func ExecuteSpellAction(characterName, spellName string, action ActionType) error {
	ch, err := LoadCharacter(characterName)
	if err != nil {
		return err
	}

	spells, err := domain.LoadSpellsCSV("databases/5e-SRD-Spells.csv")
	if err != nil {
		return fmt.Errorf("failed to load spells: %v", err)
	}

	spell, found := domain.FindSpell(spells, spellName)
	if !found {
		return fmt.Errorf("spell %q not found", spellName)
	}

	maxSlotLevel := ch.GetMaxSpellSlotLevel()

    if spell.Level > maxSlotLevel {
        fmt.Println("the spell has higher level than the available spell slots")
		os.Exit(1)
    }

	switch action {
	case LearnAction:
		if err := domain.LearnSpell(ch, *spell); err != nil {
			return err
		}
	case PrepareAction:
		if err := domain.PrepareSpell(ch, *spell); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown spell action")
	}

	if err := SaveCharacter(*ch); err != nil {
		return fmt.Errorf("failed to save character: %v", err)
	}

	return nil
}

func IsSpellcaster(character *domain.Character) bool {
	class := strings.ToLower(character.Class.Name)
	return class == "wizard" || class == "sorcerer" || class == "cleric" || class == "druid" || class == "bard" || class == "warlock"
}

func GetSpellcastingAbilityFullName(character *domain.Character) string {
	switch strings.ToLower(character.Class.Name) {
	case "wizard":
		return "intelligence"
	case "cleric", "druid":
		return "wisdom"
	case "sorcerer", "warlock", "bard":
		return "charisma"
	default:
		return ""
	}
}

func GetSpellcastingAbility(character *domain.Character) string {
	switch strings.ToLower(character.Class.Name) {
	case "wizard":
		return "INT"
	case "cleric", "druid":
		return "WIS"
	case "sorcerer", "warlock", "bard":
		return "CHA"
	default:
		return ""
	}
}

func GetSpellSaveDC(character *domain.Character) int8 {
	ability := GetSpellcastingAbility(character)
	if ability == "" {
		return 0
	}
	return 8 + character.Level.GetProficiencyBonus() + character.GetAbilityModificator(ability)
}

func GetSpellAttackBonusString(character *domain.Character) string {
	ability := GetSpellcastingAbility(character)
	if ability == "" {
		return "+0"
	}
	value := character.Level.GetProficiencyBonus() + character.GetAbilityModificator(ability)
	if value >= 0 {
		return fmt.Sprintf("+%d", value)
	}
	return fmt.Sprint(value)
}