package main

import (
	"archive/zip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

const graphicsRoot = "/data/dmz/graphics"

func main() {
	r := gin.Default()

	// Serve static files (for banner, etc.)
	r.Static("/static", "./static")

	// Serve static frontend
	r.Static("/web", "./web")

	// API endpoints
	r.GET("/api/models", getModels)
	r.GET("/api/zipPath", getZipPath)
	r.GET("/api/dates/:model", getDates)
	r.GET("/api/domains/:model/:date", getDomains)
	r.GET("/api/images/:model/:date/:domain", getImages)
	r.GET("/api/image/:model/:date/:domain/:image", serveImage)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}

func getModels(c *gin.Context) {
	entries, err := os.ReadDir(graphicsRoot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var models []string
	for _, e := range entries {
		if e.IsDir() {
			models = append(models, e.Name())
		}
	}
	c.JSON(http.StatusOK, models)
}

func getZipPath(c *gin.Context) {
	zipPath := filepath.Join(graphicsRoot, "files.zip")
	c.JSON(http.StatusOK, gin.H{"zipPath": zipPath})
}

func getDates(c *gin.Context) {
	model := c.Param("model")
	modelPath := filepath.Join(graphicsRoot, model)
	entries, err := os.ReadDir(modelPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var dates []string
	for _, e := range entries {
		if e.IsDir() {
			dates = append(dates, e.Name())
		}
	}
	// Sort dates in reverse order (most recent first)
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	c.JSON(http.StatusOK, dates)
}

func getDomains(c *gin.Context) {
	model := c.Param("model")
	date := c.Param("date")
	datePath := filepath.Join(graphicsRoot, model, date)
	entries, err := os.ReadDir(datePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var domains []string
	for _, e := range entries {
		if e.IsDir() {
			domains = append(domains, e.Name())
		}
	}
	// Desired order
	desiredOrder := []string{"full", "NW", "NC", "NE", "SW", "SC", "SE"}
	var orderedDomains []string
	domainSet := make(map[string]bool)
	for _, d := range domains {
		domainSet[d] = true
	}
	for _, d := range desiredOrder {
		if domainSet[d] {
			orderedDomains = append(orderedDomains, d)
		}
	}
	// Add any domains not in desiredOrder at the end
	for _, d := range domains {
		found := false
		for _, od := range desiredOrder {
			if d == od {
				found = true
				break
			}
		}
		if !found {
			orderedDomains = append(orderedDomains, d)
		}
	}
	c.JSON(http.StatusOK, orderedDomains)
}

func getImages(c *gin.Context) {
	model := c.Param("model")
	date := c.Param("date")
	domain := c.Param("domain")
	zipPath := filepath.Join(graphicsRoot, model, date, domain, "files.zip")
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer func() {
		if err := reader.Close(); err != nil {
			// Log the error since response may have already been sent
			// Optionally, use a logger instead of printing
			println("Error closing zip reader:", err.Error())
		}
	}()
	var images []string
	for _, f := range reader.File {
		if strings.HasSuffix(f.Name, ".png") {
			images = append(images, f.Name)
		}
	}
	// Sort images alphabetically
	sort.Strings(images)
	c.JSON(http.StatusOK, images)
}

func serveImage(c *gin.Context) {
	model := c.Param("model")
	date := c.Param("date")
	domain := c.Param("domain")
	image := c.Param("image")
	zipPath := filepath.Join(graphicsRoot, model, date, domain, "files.zip")
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer func() {
		if err := reader.Close(); err != nil {
			// Log the error since response may have already been sent
			println("Error closing zip reader:", err.Error())
		}
	}()
	for _, f := range reader.File {
		if f.Name == image {
			file, err := f.Open()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			defer func() {
				if err := file.Close(); err != nil {
					// Log the error since response may have already been sent
					println("Error closing image file:", err.Error())
				}
			}()
			c.Header("Content-Type", "image/png")
			if _, err := io.Copy(c.Writer, file); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
}
