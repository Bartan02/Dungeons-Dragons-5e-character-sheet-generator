package domain

import "math"
import "fmt"

func (c *Character) GetAbilityScore(abilityName string, includeAbilityScoresIncrease bool) int8 {
	if value, isMapContainsKey := c.Race.AbilityScoresIncrease[abilityName]; isMapContainsKey && includeAbilityScoresIncrease {
		return c.AbilityScores[abilityName] + value
	}
	return c.AbilityScores[abilityName]
}

func (c *Character) GetAbilityModificator(abilityName string, includeAbilityScoresIncrease bool) int8 {
	abilityScore := c.GetAbilityScore(abilityName, includeAbilityScoresIncrease)
	return int8(math.Floor((float64(abilityScore) - 10) / 2))
}

func (c *Character) GetAbilityModificatorString(abilityName string, includeAbilityScoresIncrease bool) string {
	value := c.GetAbilityModificator(abilityName, includeAbilityScoresIncrease)
	if value >= 0 {
		return fmt.Sprintf("+%d", value)
	}
	return fmt.Sprint(value)
}
