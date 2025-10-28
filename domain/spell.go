package domain

import (
	"fmt"
	"math"
	"os"
	"strings"
)

type Spell struct {
	Name    string   `json:"name"`
	Level   int8     `json:"level"`
	Classes []string `json:"classes"`
	School  string   `json:"school,omitempty"`
	Range   string   `json:"range,omitempty"`
}

func (c *Character) LearnSpell(spell Spell) error {
	className := c.Class.Name

	if !contains(spell.Classes, className) {
		fmt.Println("this class can't cast spells")
		os.Exit(1)
	}

	if isPreparedCaster(className) {
		fmt.Println("this class prepares spells and can't learn them")
		os.Exit(1)
	}

	if c.Level.Level < spell.Level {
		fmt.Printf("%s cannot learn level %d spells at level %d\n", c.CharacterName, spell.Level, c.Level.Level)
		os.Exit(1)
	}

	for _, s := range c.LearnedSpells {
		if strings.EqualFold(s, spell.Name) {
			fmt.Printf("%s already knows %s\n", c.CharacterName, spell.Name)
			os.Exit(1)
		}
	}

	c.LearnedSpells = append(c.LearnedSpells, spell.Name)
	return nil
}

func (c *Character) PrepareSpell(spell Spell) error {
	className := c.Class.Name

	if !contains(spell.Classes, className) {
		fmt.Println("this class can't cast spells")
		os.Exit(1)
	}

	if !isPreparedCaster(className) {
		fmt.Println("this class learns spells and can't prepare them")
		os.Exit(1)
	}

	if c.Level.GetLevel() < spell.Level {
		fmt.Printf("%s cannot prepare level %d spells at level %d\n", c.CharacterName, spell.Level, c.Level.Level)
		os.Exit(1)
	}

	for _, s := range c.PreparedSpells {
		if strings.EqualFold(s, spell.Name) {
			fmt.Printf("%s already prepared %s\n", c.CharacterName, spell.Name)
			os.Exit(1)
		}
	}

	c.PreparedSpells = append(c.PreparedSpells, spell.Name)
	return nil
}

func (c *Character) GetMaxSpellSlotLevel() int8 {
	MaxSpellSlotLevel := int8(0)
	for level := range c.SpellSlots {
		if level > MaxSpellSlotLevel {
			MaxSpellSlotLevel = level
		}
	}
	return MaxSpellSlotLevel
}

func GetSpellSlots(className string, level int8) map[int8]int8 {
	slots := make(map[int8]int8)

	fullCasterSlots := map[int8]map[int8]int8{
		1:  {1: 2},
		2:  {1: 3},
		3:  {1: 4, 2: 2},
		4:  {1: 4, 2: 3},
		5:  {1: 4, 2: 3, 3: 2},
		6:  {1: 4, 2: 3, 3: 3},
		7:  {1: 4, 2: 3, 3: 3, 4: 1},
		8:  {1: 4, 2: 3, 3: 3, 4: 2},
		9:  {1: 4, 2: 3, 3: 3, 4: 3, 5: 1},
		10: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2},
		11: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1},
		12: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1},
		13: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1},
		14: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1},
		15: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1},
		16: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1},
		17: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1, 9: 1},
		18: {1: 4, 2: 3, 3: 3, 4: 3, 5: 3, 6: 1, 7: 1, 8: 1, 9: 1},
		19: {1: 4, 2: 3, 3: 3, 4: 3, 5: 3, 6: 2, 7: 1, 8: 1, 9: 1},
		20: {1: 4, 2: 3, 3: 3, 4: 3, 5: 3, 6: 2, 7: 2, 8: 1, 9: 1},
	}

	// Warlock (Pact Magic) progression table
	warlockSlots := map[int8]struct {
		SlotLevel int8
		NumSlots  int8
	}{
		1:  {1, 1},
		2:  {1, 2},
		3:  {2, 2},
		4:  {2, 2},
		5:  {3, 2},
		6:  {3, 2},
		7:  {4, 2},
		8:  {4, 2},
		9:  {5, 2},
		10: {5, 2},
		11: {5, 3},
		12: {5, 3},
		13: {5, 3},
		14: {5, 3},
		15: {5, 3},
		16: {5, 3},
		17: {5, 4},
		18: {5, 4},
		19: {5, 4},
		20: {5, 4},
	}

	class := strings.ToLower(className)

	switch class {
	case "wizard", "sorcerer", "cleric", "druid", "bard":
		if table, ok := fullCasterSlots[level]; ok {
			slots = table
		}
		switch class {
		case "wizard", "cleric", "druid":
			slots[0] = 5
		case "sorcerer":
			slots[0] = 6
		default:
			slots[0] = 4
		}

	case "paladin", "ranger":
		halfLevel := int8(math.Floor(float64(level) / 2))
		if table, ok := fullCasterSlots[halfLevel]; ok {
			slots = table
		}

	case "fighter", "rogue":
		thirdLevel := int8(math.Floor(float64(level) / 3))
		if table, ok := fullCasterSlots[thirdLevel]; ok {
			slots = table
		}
		slots[0] = 0

	case "warlock":
		if data, ok := warlockSlots[level]; ok {
			slots[data.SlotLevel] = data.NumSlots
			slots[0] = 4
		}

	default:
		slots = make(map[int8]int8)
	}

	return slots
}

func FindSpell(spells []Spell, name string) (*Spell, bool) {
	for _, s := range spells {
		if strings.EqualFold(s.Name, name) {
			return &s, true
		}
	}
	return nil, false
}

func isPreparedCaster(class string) bool {
	prepared := []string{"Cleric", "Druid", "Paladin", "Wizard"}
	return contains(prepared, class)
}

func contains(arr []string, val string) bool {
	for _, v := range arr {
		if strings.EqualFold(v, val) {
			return true
		}
	}
	return false
}
