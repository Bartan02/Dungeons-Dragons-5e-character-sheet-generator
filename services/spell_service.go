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

func ExecuteSpellAction(characterName, spellName string, action ActionType, useApi bool) error {
	character, err := LoadCharacter(characterName)
	if err != nil {
		return err
	}

	var spell domain.Spell

	if useApi{
		
		spell.Name = spellName
		spell, err = FetchSpellFromAPI(spell)
		if err != nil {
			return err
		}
	} else {
		spells, err := domain.LoadSpellsCSV("databases/5e-SRD-Spells.csv")
		if err != nil {
			return fmt.Errorf("failed to load spells: %v", err)
		}

		soughtSpell, found := domain.FindSpell(spells, spellName)
		if !found {
			return fmt.Errorf("spell %q not found", spellName)
		}
		spell = *soughtSpell
	}

	
	maxSlotLevel := character.GetMaxSpellSlotLevel()

    if spell.Level > maxSlotLevel {
        fmt.Println("the spell has higher level than the available spell slots")
		os.Exit(1)
    }

	switch action {
	case LearnAction:
		if err := character.LearnSpell(spell); err != nil {
			return err
		}
		fmt.Printf("Learned spell %s\n", spellName)
	case PrepareAction:
		if err := character.PrepareSpell(spell); err != nil {
			return err
		}
		fmt.Printf("Prepared spell %s\n", spellName)
	default:
		return fmt.Errorf("unknown spell action")
	}

	if err := SaveCharacter(*character); err != nil {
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