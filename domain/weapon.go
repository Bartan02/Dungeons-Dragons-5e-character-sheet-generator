package domain

type Weapon struct {
	Name string `json:"name"`
	NormalRange int `json:"range,omitempty"`
	IsTwoHanded bool `json:"two_handed,omitempty"`
}