package infrastructure

import (
	"badamczyk/dnd/domain"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const charactersDir = "data/characters"

func CheckCharacterDir() {
	_, err := os.Stat(charactersDir)
	if err != nil {
		if os.IsNotExist(err) {
			err := os.MkdirAll(charactersDir, os.ModePerm)
			if err != nil {
				fmt.Fprintf(os.Stdout, "error creating characters directory: %v\n", err)
				os.Exit(1)
			}
		}
	}
}

func LoadCharacter(name string) (*domain.Character, error) {
	filePath := filepath.Join(charactersDir, name+".json")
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

func LoadCharacters() ([]domain.Character, error) {
	files, err := os.ReadDir(charactersDir)
	if err != nil {
		return nil, fmt.Errorf("error reading characters directory: %w", err)
	}

	var characters []domain.Character
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		character, err := LoadCharacter(file.Name()[:len(file.Name())-5])
		if err != nil {
			return nil, err
		}
		characters = append(characters, *character)
	}
	return characters, nil
}

func SaveCharacter(character domain.Character) error {
	filePath := filepath.Join(charactersDir, character.CharacterName+".json")
	data, err := json.MarshalIndent(character, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling character: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}

func DeleteCharacter(name string) {
	filePath := filepath.Join(charactersDir, name+".json")
	if err := os.Remove(filePath); err != nil {
		fmt.Fprintf(os.Stdout, "character %q not found\n", name)
		os.Exit(0)
	}
	fmt.Fprintf(os.Stdout, "deleted %s\n", name)
}
