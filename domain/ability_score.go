package domain

import "math"
import "fmt"

func (character *Character) GetAbilityScore(ability_name string) int8{
	if value, isMapContainsKey := character.Race.Ability_scores_increase[ability_name]; isMapContainsKey {
		return character.Ability_scores[ability_name] + value
	}
	return character.Ability_scores[ability_name]
}

func (character *Character) GetAbilityModificator(ability_name string) int8{
	abilityScore := character.GetAbilityScore(ability_name)
	return int8((math.Floor((float64(abilityScore) - 10) / 2)))
}

func (character *Character) GetAbilityModificatorString(ability_name string) string{
	value := character.GetAbilityModificator(ability_name)
	if value >= 0 {
		return fmt.Sprintf("+%d", value)
	}
	return fmt.Sprint(value)
}