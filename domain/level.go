package domain

import "fmt"
import "math"

type Level struct{
	Level int8
}

func AssignLevel(new_level int8) (Level, error){
	if new_level <= 0 || new_level > 20 {
		return Level{}, fmt.Errorf("Level %q does not match DnD requirements! Change the level to the value between 1-20", new_level)
	}
	return Level{
		Level: new_level,
	}, nil
}

func (existing_level *Level) ChangeLevel(new_level int8) (error){
	if new_level <= 0 || new_level > 20 {
		return fmt.Errorf("Level %q does not match DnD requirements! Change the level to the value between 1-20", new_level)
	}
	existing_level.Level = new_level
	return nil
}

func (existing_level *Level) GetLevel() int8{
	return existing_level.Level
}

func (existing_level *Level) GetProficiencyBonus() int8{
	return int8(math.Ceil(float64(existing_level.Level) / 4)) + 1
}

func (existing_level *Level) GetProficiencyBonusString() string{
	return fmt.Sprintf("+%d", int8(math.Ceil(float64(existing_level.Level)/4))+1)
}