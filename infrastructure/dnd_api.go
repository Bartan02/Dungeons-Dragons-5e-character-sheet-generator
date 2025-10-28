package infrastructure

import (
	"badamczyk/dnd/domain"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const baseURL = "https://www.dnd5eapi.co/api"

type EnrichmentOptions struct {
	Concurrency int // number of concurrent requests
	RatePerSec  int // max requests per second
}

func FetchWeaponFromAPI(w domain.Weapon) (domain.Weapon, error) {
	type result struct {
		weapon domain.Weapon
		err    error
	}

	ch := make(chan result, 1)
	go func() {
		client := &http.Client{}
		url := fmt.Sprintf("%s/equipment/%s", baseURL, normalizeName(w.Name))
		resp, err := client.Get(url)
		if err != nil {
			ch <- result{w, fmt.Errorf("failed to fetch weapon %q: %w", w.Name, err)}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			ch <- result{w, fmt.Errorf("weapon %q API returned %s", w.Name, resp.Status)}
			return
		}

		var data struct {
			Range struct {
				Normal int `json:"normal"`
			} `json:"range"`
			Properties []struct {
				Name string `json:"name"`
			} `json:"properties"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			ch <- result{w, fmt.Errorf("failed to decode weapon %q: %w", w.Name, err)}
			return
		}

		w.NormalRange = data.Range.Normal
		for _, p := range data.Properties {
			if p.Name == "Two-Handed" {
				w.IsTwoHanded = true
				break
			}
		}

		ch <- result{w, nil}
	}()

	res := <-ch
	return res.weapon, res.err
}

func FetchArmorFromAPI(a domain.Armor) (domain.Armor, error) {
	type result struct {
		armor domain.Armor
		err   error
	}

	ch := make(chan result, 1)
	go func() {
		client := &http.Client{}
		url := fmt.Sprintf("%s/equipment/%s", baseURL, normalizeName(a.Name))
		resp, err := client.Get(url)
		if err != nil {
			ch <- result{a, fmt.Errorf("failed to fetch armor %q: %w", a.Name, err)}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			ch <- result{a, fmt.Errorf("armor %q API returned %s", a.Name, resp.Status)}
			return
		}

		var data struct {
			ArmorClass struct {
				Base     int  `json:"base"`
				DexBonus bool `json:"dex_bonus"`
			} `json:"armor_class"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			ch <- result{a, fmt.Errorf("failed to decode armor %q: %w", a.Name, err)}
			return
		}

		a.ArmorClass.Base = int8(data.ArmorClass.Base)
		a.ArmorClass.DexBonus = data.ArmorClass.DexBonus
		ch <- result{a, nil}
	}()

	res := <-ch
	return res.armor, res.err
}

func FetchSpellFromAPI(s domain.Spell) (domain.Spell, error) {
	type result struct {
		spell domain.Spell
		err   error
	}

	ch := make(chan result, 1)
	go func() {
		client := &http.Client{}
		url := fmt.Sprintf("%s/spells/%s", baseURL, normalizeName(s.Name))
		resp, err := client.Get(url)
		if err != nil {
			ch <- result{s, fmt.Errorf("failed to fetch spell %q: %w", s.Name, err)}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			ch <- result{s, fmt.Errorf("spell %q API returned %s", s.Name, resp.Status)}
			return
		}

		var data struct {
			School struct {
				Name string `json:"name"`
			} `json:"school"`
			Range   string `json:"range"`
			Level   int8   `json:"level"`
			Classes []struct {
				Name string `json:"name"`
			} `json:"classes"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			ch <- result{s, fmt.Errorf("failed to decode spell %q: %w", s.Name, err)}
			return
		}

		s.School = data.School.Name
		s.Range = data.Range
		s.Level = data.Level
		for _, c := range data.Classes {
			s.Classes = append(s.Classes, c.Name)
		}

		ch <- result{s, nil}
	}()

	res := <-ch
	return res.spell, res.err
}

func normalizeName(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", "-"))
}
