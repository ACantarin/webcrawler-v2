package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/ACantarin/webcrawler-v2/pkg/portals"
	"github.com/PuerkitoBio/goquery"
)

func main() {
	portalName := os.Args[1]
	p := portals.GetPortal(portalName)
	if p == nil {
		log.Fatal("Portal não encontrado")
	}

	info := p.GetInfo()
	fmt.Println("Coletando notícias de:", info.Name)

	resp, err := http.Get(info.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	dirName := "articles/" + p.GetInfo().Folder

	os.MkdirAll(dirName, os.ModePerm)

	filePath := dirName + "/articles.csv"
	file, err := os.Create(filePath)
	if err != nil {
		log.Fatal("Não foi possível criar o arquivo", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Título", "Link"})

	articles := p.ExtractArticles(doc)

	for _, a := range articles {
		fmt.Printf("• %s — %s\n", a.Title, a.Link)
		writer.Write([]string{a.Title, a.Link})
	}
}
