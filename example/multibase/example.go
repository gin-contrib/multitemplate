package main

import (
	"embed"
	"io/fs"
	"log"
	"path"

	"github.com/gin-contrib/multitemplate"

	"github.com/gin-gonic/gin"
)

//go:embed templates
var templates embed.FS

func main() {
	router := newRouter()
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func newRouter() *gin.Engine {
	router := gin.Default()
	router.HTMLRender = loadTemplates(templates)
	router.GET("/admin", func(c *gin.Context) {
		c.HTML(200, "admin.html", gin.H{
			"title": "Welcome!",
		})
	})
	router.GET("/article", func(c *gin.Context) {
		c.HTML(200, "article.html", gin.H{
			"title": "Html5 Article Engine",
		})
	})

	return router
}

func loadTemplates(templatesFS fs.FS) multitemplate.Renderer {
	r := multitemplate.NewRenderer()
	groups := []struct {
		layout  string
		pattern string
	}{
		{"templates/layouts/article-base.html", "templates/articles/*.html"},
		{"templates/layouts/admin-base.html", "templates/admins/*.html"},
	}
	for _, group := range groups {
		pages, err := fs.Glob(templatesFS, group.pattern)
		if err != nil {
			panic(err)
		}
		for _, page := range pages {
			// Parse each page with its layout so shared template names stay separate.
			r.AddFromFS(path.Base(page), templatesFS, group.layout, page)
		}
	}
	return r
}
