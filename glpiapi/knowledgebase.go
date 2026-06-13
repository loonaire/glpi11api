package glpiapi

import (
	"encoding/json"
	"time"
)

type KnowledgeBase []KnowledgebaseArticle

type KnowledgebaseArticle struct {
	Revisions            []Revisions    `json:"revisions"`
	Name                 string         `json:"name"`
	Views                int            `json:"views"`
	Categories           []Categories   `json:"categories"`
	ID                   int            `json:"id"`
	Content              string         `json:"content"`
	ShowInServiceCatalog bool           `json:"show_in_service_catalog"`
	Description          string         `json:"description"`
	DateCreation         time.Time      `json:"date_creation"`
	IsRecursive          bool           `json:"is_recursive"`
	IsPinned             bool           `json:"is_pinned"`
	DateMod              time.Time      `json:"date_mod"`
	DateEnd              time.Time      `json:"date_end"`
	Entity               Entity         `json:"entity"`
	Translations         []Translations `json:"translations"`
	IsFaq                bool           `json:"is_faq"`
	Illustration         string         `json:"illustration"`
	DateBegin            time.Time      `json:"date_begin"`
	User                 User           `json:"user"`
}
type Revisions struct {
	Language string `json:"language"`
	Date     string `json:"date"`
	ID       int    `json:"id"`
	Revision int    `json:"revision"`
}
type Categories struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Translations struct {
	Language string `json:"language"`
	Name     string `json:"name"`
	ID       int    `json:"id"`
}
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func JsonToKnowledgeBaseArticle(jsonData string) (KnowledgebaseArticle, error) {
	knowledgeBaseItem := &KnowledgebaseArticle{}
	err := json.Unmarshal([]byte(jsonData), knowledgeBaseItem)
	if err != nil {
		return *knowledgeBaseItem, err
	}
	return *knowledgeBaseItem, nil
}
