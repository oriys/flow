package api

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SetupStatic configures static file serving for the SPA
func SetupStatic(engine *gin.Engine, staticFS embed.FS) error {
	// Get the dist subdirectory
	distFS, err := fs.Sub(staticFS, "dist")
	if err != nil {
		return err
	}

	// Read index.html once at startup
	indexHTML, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		return err
	}

	// Serve static assets from /assets/*
	engine.GET("/assets/*filepath", func(c *gin.Context) {
		filepath := strings.TrimPrefix(c.Param("filepath"), "/")
		file, err := distFS.Open("assets/" + filepath)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}

		// Set content type based on extension
		contentType := "application/octet-stream"
		if strings.HasSuffix(filepath, ".js") {
			contentType = "application/javascript"
		} else if strings.HasSuffix(filepath, ".css") {
			contentType = "text/css"
		} else if strings.HasSuffix(filepath, ".svg") {
			contentType = "image/svg+xml"
		} else if strings.HasSuffix(filepath, ".png") {
			contentType = "image/png"
		} else if strings.HasSuffix(filepath, ".jpg") || strings.HasSuffix(filepath, ".jpeg") {
			contentType = "image/jpeg"
		}

		c.Data(http.StatusOK, contentType, content)
	})

	// Serve vite.svg
	engine.GET("/vite.svg", func(c *gin.Context) {
		file, err := distFS.Open("vite.svg")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		defer file.Close()
		content, _ := io.ReadAll(file)
		c.Data(http.StatusOK, "image/svg+xml", content)
	})

	// Serve index.html at root
	engine.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	// SPA fallback - serve index.html for all unmatched routes
	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// Don't serve index.html for API routes
		if strings.HasPrefix(path, "/api/") ||
			strings.HasPrefix(path, "/health") ||
			strings.HasPrefix(path, "/ready") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		// Serve index.html for SPA routes
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	return nil
}
