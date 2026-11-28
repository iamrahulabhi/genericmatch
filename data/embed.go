package data

import _ "embed"

//go:embed synonyms.json
var synonymsJSON string

// IngredientSynonymsJSON returns the embedded catalogue ingredient aliases.
func IngredientSynonymsJSON() string {
	return synonymsJSON
}
