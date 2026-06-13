package main

import (
	"fmt"
	"glpikbtopdf/glpiapi"
	"log/slog"
)

func main() {
	// connexion à GLPI
	glpiClient := glpiapi.NewGlpiApiClient("http://127.0.0.1:8080/api.php/v2.2", "appID", "secret", "username", "password")
	connError := glpiClient.LoadAccessToken()
	if connError != nil {
		fmt.Println(connError.Error())
		return
	}
	// récupère la base de connaissance
	knowledgeitem, err := glpiClient.GetKnowledgebaseItem(1)
	if err != nil {
		fmt.Println(err)
		return
	}
	slog.Info("base de connaissance", slog.Any("Knowledge item ", knowledgeitem))

	fmt.Println(knowledgeitem.Content)
	/*
		// document
		document, err := glpiClient.GetDocument(1)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(document)
		slog.Info("doc", slog.Any("Document", document))
	*/
}
