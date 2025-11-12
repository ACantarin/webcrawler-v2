// portals/metalsucks.go
package portals

import "github.com/PuerkitoBio/goquery"

type MetalsucksPortal struct{}

func (m MetalsucksPortal) GetInfo() *PortalInfo {
	return &PortalInfo{
		Name:   "Metalsucks",
		Folder: "metalsucks",
		Path:   ".left-content article .post-title",
		URL:    "https://metalsucks.net",
	}
}

func (m MetalsucksPortal) ExtractArticles(doc *goquery.Document) []Article {
	var articles []Article
	info := m.GetInfo()

	doc.Find(info.Path).Each(func(i int, s *goquery.Selection) {
		title := s.Text()
		link := s.Find("a").AttrOr("href", "")
		articles = append(articles, Article{Title: title, Link: link})
	})

	return articles
}
