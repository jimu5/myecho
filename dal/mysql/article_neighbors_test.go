package mysql

import (
	"testing"
	"time"

	"myecho/model"
)

func TestArticleRepoFindPostNeighbors(t *testing.T) {
	setupMysqlRepoTestDB(t)
	repo := &ArticleDBRepo{}
	baseTime := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	previous := &ArticleModel{Title: "Previous", Type: model.ArticleTypePost, Status: int8(ARTILCE_STATUS_PUBLIC), PostTime: baseTime.Add(-time.Hour)}
	current := &ArticleModel{Title: "Current", Type: model.ArticleTypePost, Status: int8(ARTICLE_STATUS_TOP), PostTime: baseTime}
	next := &ArticleModel{Title: "Next", Type: model.ArticleTypePost, Status: int8(ARTILCE_STATUS_PUBLIC), PostTime: baseTime.Add(time.Hour)}
	draft := &ArticleModel{Title: "Draft", Type: model.ArticleTypePost, Status: int8(ARTICLE_STATUS_DRAFT), PostTime: baseTime.Add(30 * time.Minute)}
	page := &ArticleModel{Title: "Page", Type: model.ArticleTypePage, Status: int8(ARTILCE_STATUS_PUBLIC), PostTime: baseTime.Add(45 * time.Minute)}
	for _, article := range []*ArticleModel{previous, current, next, draft, page} {
		if err := repo.Create(article); err != nil {
			t.Fatalf("create %s: %v", article.Title, err)
		}
	}

	gotPrevious, gotNext, err := repo.FindPostNeighbors(current)
	if err != nil {
		t.Fatalf("FindPostNeighbors() error = %v", err)
	}
	if gotPrevious == nil || gotPrevious.ID != previous.ID || gotPrevious.Title != previous.Title {
		t.Fatalf("previous = %+v, want %d", gotPrevious, previous.ID)
	}
	if gotNext == nil || gotNext.ID != next.ID || gotNext.Title != next.Title {
		t.Fatalf("next = %+v, want %d", gotNext, next.ID)
	}

	gotPrevious, gotNext, err = repo.FindPostNeighbors(page)
	if err != nil || gotPrevious != nil || gotNext != nil {
		t.Fatalf("page neighbors = %+v %+v, err=%v", gotPrevious, gotNext, err)
	}
}

func TestArticleTimeRangeAndNeighborsPreserveNanosecondsAcrossOffsets(t *testing.T) {
	setupMysqlRepoTestDB(t)
	repo := &ArticleDBRepo{}
	boundary := time.Date(2025, 1, 1, 0, 0, 0, 999999999, time.UTC)
	east := time.FixedZone("UTC+15:45", (15*60+45)*60)
	west := time.FixedZone("UTC-12", -12*60*60)
	category := &CategoryModel{Name: "Dates", Type: model.CategoryTypeArticle}
	categories := &CategoryRepo{}
	if err := categories.Create(category); err != nil {
		t.Fatal(err)
	}
	first := &ArticleModel{Title: "At boundary", PostTime: boundary.In(east)}
	after := &ArticleModel{Title: "Next second", PostTime: boundary.Add(time.Nanosecond).In(west)}
	before := &ArticleModel{Title: "Immediately before", PostTime: boundary.Add(-time.Nanosecond).In(east)}
	tied := &ArticleModel{Title: "Same instant", PostTime: boundary.In(west)}
	scheduled := &ArticleModel{Title: "Scheduled", PostTime: time.Now().Add(time.Hour).In(west)}
	for _, post := range []*ArticleModel{first, after, before, tied, scheduled} {
		post.CategoryUID = category.UID
		if err := repo.Create(post); err != nil {
			t.Fatal(err)
		}
	}
	matched, err := repo.PageFindByCommonParam(&PageFindParam{NoPage: true}, ArticleCommonQueryParam{DateFrom: &boundary, DateTo: &boundary})
	if err != nil || len(matched) != 2 || matched[0].ID != tied.ID || matched[1].ID != first.ID {
		t.Fatalf("exact date range = %v, error = %v", matched, err)
	}
	for _, want := range []struct{ previous, current, next *ArticleModel }{{before, first, tied}, {first, tied, after}} {
		previous, next, err := repo.FindPostNeighbors(want.current)
		if err != nil || previous == nil || next == nil || previous.ID != want.previous.ID || next.ID != want.next.ID {
			t.Fatalf("neighbors for %q: previous=%v next=%v error=%v", want.current.Title, previous, next, err)
		}
	}
	related, err := repo.FindRelatedPosts(first, 5)
	if err != nil || len(related) != 3 || related[0].ID != after.ID || related[1].ID != tied.ID || related[2].ID != before.ID {
		t.Fatalf("related articles = %v, error = %v", related, err)
	}
	counts, err := categories.DisplayablePostCounts()
	if err != nil || counts[category.UID] != 4 {
		t.Fatalf("category article counts = %v, error = %v", counts, err)
	}
}
