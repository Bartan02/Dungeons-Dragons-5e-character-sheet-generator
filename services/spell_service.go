package services

import (
	"badamczyk/dnd/domain"
	"fmt"
	"os"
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