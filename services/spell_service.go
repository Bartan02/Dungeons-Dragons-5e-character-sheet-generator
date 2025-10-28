package services

import (
	"badamczyk/dnd/domain"
	"badamczyk/dnd/infrastructure"
	"fmt"
	"os"
)

type ActionType int

const (
	LearnAction ActionType = iota
	PrepareAction
)

func ExecuteSpellAction(characterName, spellName string, action ActionType, useApi bool) error {
	character, err := infrastructure.LoadCharacter(characterName)
	if err != nil {
		return err
	}

	var spell domain.Spell

	if useApi {
		spell.Name = spellName
		spell, err = infrastructure.FetchSpellFromAPI(spell)
		if err != nil {
			return err
		}
	} else {
		spells, err := infrastructure.LoadSpellsCSV("data/5e-SRD-Spells.csv")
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

	if err := infrastructure.SaveCharacter(*character); err != nil {
		return fmt.Errorf("failed to save character: %v", err)
	}

	return nil
}
