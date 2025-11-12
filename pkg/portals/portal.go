// portals/portal.go
package portals

import "github.com/PuerkitoBio/goquery"

type Portal interface {
	GetInfo() *PortalInfo
	ExtractArticles(doc *goquery.Document) []Article
}

type PortalInfo struct {
	Name   string
	Folder string
	Path   string
	URL    string
}

type Article struct {
	Title string
	Link  string
}
