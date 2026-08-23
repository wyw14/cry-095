package http

import (
	"errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Page struct {
	Number, Size int
	Sort, Cursor string
	Filters      map[string]string
}

func parsePage(c *gin.Context, sorts, filters map[string]bool) (Page, error) {
	page := Page{Number: 1, Size: 20, Sort: "created_at", Cursor: c.Query("cursor"), Filters: map[string]string{}}
	var err error
	if raw := c.Query("page"); raw != "" {
		page.Number, err = strconv.Atoi(raw)
		if err != nil || page.Number < 1 {
			return Page{}, errors.New("invalid page")
		}
	}
	if raw := c.Query("size"); raw != "" {
		page.Size, err = strconv.Atoi(raw)
		if err != nil || page.Size < 1 || page.Size > 100 {
			return Page{}, errors.New("invalid size")
		}
	}
	if raw := c.Query("sort"); raw != "" {
		if !sorts[raw] {
			return Page{}, errors.New("unsupported sort")
		}
		page.Sort = raw
	}
	for key := range filters {
		if value := c.Query(key); value != "" {
			page.Filters[key] = value
		}
	}
	for key := range c.Request.URL.Query() {
		if key != "page" && key != "size" && key != "sort" && key != "cursor" && !filters[key] {
			return Page{}, errors.New("unsupported filter: " + key)
		}
	}
	return page, nil
}
