# D&D 5e Character Sheet Generator

A character sheet generator for Dungeons & Dragons 5th Edition (2014 rules), implementing the SRD 5.1 specification.

## Overview

This project provides a backend service and frontend interface for creating and managing D&D 5e characters. It implements core character creation rules, equipment management, and spellcasting mechanics according to the SRD 5.1.

## Features

### Character Management
- Create, Read, and Update characters
- Character attributes: name, race, class, level, ability scores, background, and proficiency bonus
- Ability scores determined through Standard Array (15/14/13/12/10/8) with racial modifiers
- Skill proficiencies based on class (racial skill proficiencies ignored)
- Skill modifiers calculated from ability scores and proficiency bonus
- Proficiency bonus progression by level

### Equipment System
- Add/remove weapons, armor, and shields
- No inventory tracking (only equipped items)

### Spellcasting
- Class-appropriate spell lists
- Known/prepared spell management
- Spell slots per level tracking
- Spell save DC, spell attack bonus, and spellcasting ability calculations

### Combat Statistics
- Armor Class (AC)
- Initiative
- Passive Perception (Passive Wisdom)

### User Interfaces
- **CLI**: Create characters, view character details, list all characters
- **Web Frontend**: Character list with links to individual character sheets

## Project Structure

```
project/
├── charactersheet.html       # Character sheet web page
├── main.go                   # Application entry point
├── go.mod                    # Go module definition
├── sonar-project.properties  # SonarQube configuration
├── data/                     # SRD data files
│   ├── 5e-SRD-Equipment.csv
│   └── 5e-SRD-Spells.csv
├── domain/                   # Core domain models
│   ├── ability_score.go
│   ├── armor.go
│   ├── character.go
│   ├── character_test.go
│   ├── class.go
│   ├── equipment.go
│   ├── level.go
│   ├── race.go
│   ├── spell.go
│   └── weapon.go
├── infrastructure/           # Data access layer
│   ├── backend_server.go
│   ├── character_repository.go
│   ├── dnd_api.go
│   └── spell_repository.go
├── services/                 # Business logic layer
│   ├── backend_service.go
│   ├── character_service.go
│   ├── equipment_service.go
│   └── spell_service.go
└── frontend_files/           # Web UI assets
    ├── character_display.js
    ├── character_list.js
    ├── normalize.css
    └── style.css
```

## Prerequisites

- Go 1.x or higher
- Modern web browser (for frontend)

## Installation

```bash
git clone <repository-url>
cd Dungeons-Dragons-5e-character-sheet-generator
go mod download
```

## Usage

### Running the Application

```bash
go run main.go
```

### Web Interface

Access the character list and sheets through your browser at the configured port.

## Implementation Notes

- Implements **SRD 5.1 (D&D 5e 2014 rules)** only
- Main classes only (no subclasses)
- When choosing proficiencies from a list, selects first items alphabetically
- Duplicate proficiencies from race/class combinations are not handled
- Level-up bonuses beyond proficiency bonus and spell slots are ignored
- Only tracks equipped gear (no inventory system)

## Technologies

- **Backend**: Go
- **Frontend**: HTML, CSS, JS, Go
- **Data Storage**: CSV files for SRD data
