package services

import (
	"badamczyk/dnd/domain"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func CreateNewCharacter(name string, race string, class string, level int8, str int8, dex int8, con int8, intt int8, wis int8, cha int8) domain.Character{
	return domain.NewCharacter(name, race, class, level, str, dex, con, intt, wis, cha)
}

func LoadCharacter(name string) (*domain.Character, error) {
	filePath := filepath.Join("databases/characters", name+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("character %q not found", name)
	}

	var character domain.Character
	if err := json.Unmarshal(data, &character); err != nil {
		return nil, fmt.Errorf("error unmarshalling character %q: %w", name, err)
	}
	return &character, nil
}

func SaveCharacter(character domain.Character) error {
	filePath := filepath.Join("databases/characters", character.Character_name+".json")
	data, err := json.MarshalIndent(character, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling character: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}