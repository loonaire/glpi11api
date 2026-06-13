package glpiapi

import (
	"encoding/json"
	"time"
)

type Document struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Comment      string    `json:"comment"`
	DateCreation time.Time `json:"date_creation"`
	Mime         string    `json:"mime"`
	Sha1Sum      string    `json:"sha1sum"`
	Entity       Entity    `json:"entity"`
	DateMod      time.Time `json:"date_mod"`
	IsDeleted    bool      `json:"is_deleted"`
	Filename     string    `json:"filename"`
	Filepath     string    `json:"filepath"`
}

func JsonToDocument(jsonData string) (Document, error) {
	document := &Document{}
	err := json.Unmarshal([]byte(jsonData), document)
	if err != nil {
		return *document, err
	}
	return *document, nil
}
