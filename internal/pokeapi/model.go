package pokeapi

type BaseEntity struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Pokemon struct {
	ID     int    `json:"order"`
	Name   string `json:"name"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Types  []struct {
		Type BaseEntity `json:"type"`
	} `json:"types"`
	Stats []struct {
		BaseStat int        `json:"base_stat"`
		Effort   int        `json:"effort"`
		Stat     BaseEntity `json:"stat"`
	} `json:"stats"`
	Abilities []struct {
		Ability BaseEntity `json:"ability"`
	} `json:"abilities"`
}

type Evolution struct {
	EvolutionDetails []struct {
		MinLevel int `json:"min_level"`
	} `json:"evolution_details"`
	EvolvesTo []Evolution `json:"evolves_to"`
	Species   BaseEntity  `json:"species"`
}

type EvolutionChain struct {
	Chain Evolution `json:"chain"`
}
