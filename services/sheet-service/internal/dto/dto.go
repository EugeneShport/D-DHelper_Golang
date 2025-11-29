package dto

type MonsterCreateDTO struct {
	Name        string `json:"name"`
	MaxHP       int    `json:"maxHP"`
	AC          int    `json:"ac"`
	Str         int    `json:"str"`
	Dex         int    `json:"dex"`
	Con         int    `json:"con"`
	Int         int    `json:"int"`
	Wis         int    `json:"wis"`
	Cha         int    `json:"cha"`
	Experience  int    `json:"experience"`
	Description string `json:"description"`
	CreatedBy   string `json:"createdBy"`
	Status      string `json:"status"`
}

type MonsterUpdateDTO struct {
	Name        *string `json:"name"`
	MaxHP       *int    `json:"maxHP"`
	AC          *int    `json:"ac"`
	Str         *int    `json:"str"`
	Dex         *int    `json:"dex"`
	Con         *int    `json:"con"`
	Int         *int    `json:"int"`
	Wis         *int    `json:"wis"`
	Cha         *int    `json:"cha"`
	Experience  *int    `json:"experience"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

func (m MonsterUpdateDTO) ToMap() map[string]interface{} {
	out := make(map[string]interface{})

	if m.Name != nil {
		out["name"] = *m.Name
	}
	if m.MaxHP != nil {
		out["max_hp"] = *m.MaxHP
	}
	if m.AC != nil {
		out["ac"] = *m.AC
	}
	if m.Str != nil {
		out["str"] = *m.Str
	}
	if m.Dex != nil {
		out["dex"] = *m.Dex
	}
	if m.Con != nil {
		out["con"] = *m.Con
	}
	if m.Int != nil {
		out["int"] = *m.Int
	}
	if m.Wis != nil {
		out["wis"] = *m.Wis
	}
	if m.Cha != nil {
		out["cha"] = *m.Cha
	}
	if m.Experience != nil {
		out["experience"] = *m.Experience
	}
	if m.Description != nil {
		out["description"] = *m.Description
	}
	if m.Status != nil {
		out["status"] = *m.Status
	}

	return out
}
