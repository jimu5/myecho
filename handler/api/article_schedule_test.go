package api

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"myecho/handler/rtype"
	"myecho/middleware"
	"myecho/model"
)

func TestScheduledArticlesAcrossOffsets(t *testing.T) {
	setupAPITestDB(t)
	admin := createAPIUser(t, "editor", "schedule-test", model.Admin)
	app := fiber.New()
	app.Use(middleware.CommonErrorHandler)
	app.Post("/articles", middleware.Authentication, middleware.AdminRequired, ArticleCreate)
	app.Get("/articles", ArticleDisplayList)
	app.Get("/articles/:id", ArticleRetrieve)
	app.Get("/dashboard", middleware.Authentication, middleware.AdminRequired, Dashboard)

	now := time.Now()
	east := time.FixedZone("UTC+14", 14*60*60)
	west := time.FixedZone("UTC-12", -12*60*60)
	posts := []struct {
		title string
		at    time.Time
	}{
		{"Schedule older", now.Add(-2 * time.Hour).In(east)},
		{"Schedule newer", now.Add(-time.Hour).In(west)},
		{"Schedule soon", now.Add(time.Hour).In(east)},
		{"Schedule later", now.Add(2 * time.Hour).In(west)},
		{"Schedule outside the week", now.AddDate(0, 0, 7).Add(time.Hour).In(west)},
	}
	for _, post := range posts {
		body := fmt.Sprintf(`{"title":%q,"content":"sample","status":1,"post_time":%q}`, post.title, post.at.Format(time.RFC3339Nano))
		resp := doJSONRequest(t, app, fiber.MethodPost, "/articles", admin.Token, body)
		if resp.StatusCode != fiber.StatusCreated {
			t.Fatalf("create %s: HTTP %d", post.title, resp.StatusCode)
		}
		var article rtype.ArticleResponse
		if err := json.Unmarshal(decodeAPIResp(t, resp).Data, &article); err != nil {
			t.Fatal(err)
		}
		want := fiber.StatusOK
		if post.at.After(now) {
			want = fiber.StatusNotFound
		}
		detail := doJSONRequest(t, app, fiber.MethodGet, fmt.Sprintf("/articles/%d?no_read=true", article.ID), "", "")
		if detail.StatusCode != want {
			t.Errorf("detail %s: HTTP %d, want %d", post.title, detail.StatusCode, want)
		}
	}
	for _, path := range []string{"/articles", "/articles?keyword=Schedule"} {
		response := decodeAPIResp(t, doJSONRequest(t, app, fiber.MethodGet, path, "", ""))
		var visible []rtype.ArticleResponse
		if err := json.Unmarshal(response.Data, &visible); err != nil {
			t.Fatal(err)
		}
		if response.Meta["total"] != float64(2) || len(visible) != 2 || visible[0].Title != posts[1].title || visible[1].Title != posts[0].title {
			t.Errorf("%s: total=%v visible=%v", path, response.Meta["total"], visible)
		}
	}
	response := decodeAPIResp(t, doJSONRequest(t, app, fiber.MethodGet, "/dashboard", admin.Token, ""))
	var dashboard dashboardResponse
	if err := json.Unmarshal(response.Data, &dashboard); err != nil {
		t.Fatal(err)
	}
	upcoming := dashboard.ScheduledArticles
	if dashboard.ScheduledCount != 2 || len(upcoming) != 2 || upcoming[0].Title != posts[2].title || upcoming[1].Title != posts[3].title {
		t.Errorf("scheduled count=%d upcoming=%v", dashboard.ScheduledCount, upcoming)
	}
}
