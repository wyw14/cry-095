package http

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestParsePageRejectsUnknownSortAndFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?sort=secret&owner=x", nil)
	if _, err := parsePage(c, map[string]bool{"slot_start": true}, map[string]bool{"style": true}); err == nil {
		t.Fatal("unsafe sort/filter accepted")
	}
}
func TestParsePageAcceptsWhitelist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?sort=slot_start&style=jazz&page=2&size=10", nil)
	page, err := parsePage(c, map[string]bool{"slot_start": true}, map[string]bool{"style": true})
	if err != nil {
		t.Fatal(err)
	}
	if page.Number != 2 || page.Size != 10 || page.Filters["style"] != "jazz" {
		t.Fatalf("page=%+v", page)
	}
}
