package infrastructure

import (
	"badamczyk/dnd/domain"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func LoadSpellsCSV(path string) ([]domain.Spell, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open spell CSV: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read spell CSV: %v", err)
	}

	var spells []domain.Spell
	for i, rec := range records {
		if i == 0 {
			continue
		}
		level, _ := strconv.Atoi(strings.TrimSpace(rec[1]))
		spell := domain.Spell{
			Name:    strings.TrimSpace(rec[0]),
			Level:   int8(level),
			Classes: splitAndTrim(rec[2]),
		}
		spells = append(spells, spell)
	}
	return spells, nil
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
