// portals/flashscore.go
package portals

import "github.com/PuerkitoBio/goquery"

type FlashscorePortal struct{}

const BaseURL = "https://www.flashscore.com.br"

func (f FlashscorePortal) GetInfo() *PortalInfo {
	return &PortalInfo{
		Name:   "Flashscore",
		Folder: "flashscore",
		Path:   ".fsNews .wcl-wrapper_wAjqW .fsNewsSection a",
		URL:    BaseURL + "/noticias/",
	}
}

func (f FlashscorePortal) ExtractArticles(doc *goquery.Document) []Article {
	var articles []Article
	info := f.GetInfo()

	doc.Find(info.Path).Each(func(i int, s *goquery.Selection) {
		title := s.Text()
		link := BaseURL + s.AttrOr("href", "")
		articles = append(articles, Article{Title: title, Link: link})
	})

	return articles
}
