package domain

import "fmt"
import "math"

type Level struct {
	Level int8
}

func AssignLevel(newLevel int8) (Level, error) {
	if newLevel <= 0 || newLevel > 20 {
		return Level{}, fmt.Errorf("Level %q does not match DnD requirements! Change the level to the value between 1-20", newLevel)
	}
	return Level{
		Level: newLevel,
	}, nil
}

func (l *Level) GetLevel() int8 {
	return l.Level
}

func (l *Level) GetProficiencyBonus() int8 {
	return int8(math.Ceil(float64(l.Level)/4)) + 1
}

func (l *Level) GetProficiencyBonusString() string {
	return fmt.Sprintf("+%d", int8(math.Ceil(float64(l.Level)/4))+1)
}

/*
func (l *Level) ChangeLevel(newLevel int8) error {
	if newLevel <= 0 || newLevel > 20 {
		return fmt.Errorf("Level %q does not match DnD requirements! Change the level to the value between 1-20", newLevel)
	}
	l.Level = newLevel
	return nil
}
*/
