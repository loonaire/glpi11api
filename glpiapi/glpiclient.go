package glpiapi

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var httpClient *http.Client = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConnsPerHost:   10,
		ResponseHeaderTimeout: 60 * time.Second,
		DialContext:           (&net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		TLSClientConfig: &tls.Config{
			MaxVersion:         tls.VersionTLS13,
			InsecureSkipVerify: true,
		},
	},
}

const acceptLanguage = "fr_FR" // fr_FR, en_GB, ...

type GlpiApiClient struct {
	url          string
	token        Token
	clientId     string
	clientSecret string
	grandType    string
	username     string
	password     string
	scope        string
}

func NewGlpiApiClient(url string, clientId string, clientSecret string, username string, password string) *GlpiApiClient {
	if strings.HasSuffix(url, "/") {
		url = url[:len(url)-1]
		fmt.Println(url)
	}
	return &GlpiApiClient{
		url:          url,
		clientId:     clientId,
		clientSecret: clientSecret,
		grandType:    "password",
		username:     username,
		password:     password,
		scope:        "api",
	}

}

func (g *GlpiApiClient) LoadAccessToken() error {
	var tokenResponseJson Token
	data := []byte(`{"grant_type":"` + g.grandType + `","client_id":"` + g.clientId + `","client_secret":"` + g.clientSecret + `","username":"` + g.username + `","password":"` + g.password + `","scope":"` + g.scope + `"}`)
	// Créer un client HTTP avec le token automatiquement géré

	req, err := http.NewRequest("POST", g.url+"/token", bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("Content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	err = json.Unmarshal(body, &tokenResponseJson)
	if err != nil {
		return err
	}
	g.token = tokenResponseJson
	return nil
}

func (g *GlpiApiClient) MakeGetRequest(requestUrl string) (string, error) {
	req, err := http.NewRequest("GET", g.url+requestUrl, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("Accept-Language", acceptLanguage)
	req.Header.Set("Authorization", g.token.TokenType+" "+g.token.AccessToken)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

func (g *GlpiApiClient) DownloadDocument(documentId int) ([]byte, error) {
	req, err := http.NewRequest("GET", g.url+"/Management/Document/"+strconv.FormatInt(int64(documentId), 10)+"/Download", nil)
	if err != nil {
		return []byte{}, err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("Accept-Language", acceptLanguage)
	req.Header.Set("Authorization", g.token.TokenType+" "+g.token.AccessToken)
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := httpClient.Do(req)
	if err != nil {
		return []byte{}, err
	}

	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return body, nil
}

func (g *GlpiApiClient) GetKnowledgebaseItem(itemId int) (KnowledgebaseArticle, error) {
	data, err := g.MakeGetRequest("/KnowledgeBase/Article/" + strconv.FormatInt(int64(itemId), 10))
	if err != nil {
		return KnowledgebaseArticle{}, err
	}
	item, err := JsonToKnowledgeBaseArticle(data)
	if err != nil {
		return KnowledgebaseArticle{}, err
	}
	return item, nil
}

func (g *GlpiApiClient) GetDocument(documentId int) (Document, error) {
	data, err := g.MakeGetRequest("/Management/Document/" + strconv.FormatInt(int64(documentId), 10))
	if err != nil {
		return Document{}, err
	}
	doc, err := JsonToDocument(data)
	if err != nil {
		return Document{}, err
	}
	return doc, nil
}

/*
func getDocumentItem(itemId int64) (Document, error) {
	data2, err2 := glpiClient.MakeGetRequest("/Management/Document/" + strconv.FormatInt(itemId, 10))
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	fmt.Println(data2)
}
*/
