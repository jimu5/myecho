package service

import (
	"slices"
	"testing"
	"time"

	"myecho/dal/mysql"
	"myecho/model"
)

func TestPublicArticleSearchOrdersMatchesBeforePagination(t *testing.T) {
	setupServiceTestDB(t)
	const term = "读者's 100%_guide!"
	now := time.Now().UTC().Truncate(time.Second)
	public := int8(mysql.ARTILCE_STATUS_PUBLIC)
	pinned := int8(mysql.ARTICLE_STATUS_TOP)
	posts := []mysql.ArticleModel{
		{UID: "exact", Title: "读者's 100%_GUIDE!", Status: public, PostTime: now.Add(-48 * time.Hour)},
		{UID: "pinned-title", Title: term + " 续篇", Status: pinned, PostTime: now.Add(-24 * time.Hour)},
		{UID: "older-title", Title: term + " 附录", Status: public, PostTime: now.Add(-4 * time.Hour)},
		{UID: "first-title", Title: term + " 上篇", Status: public, PostTime: now},
		{UID: "second-title", Title: term + " 下篇", Status: public, PostTime: now, Password: "locked", Summary: "仅解锁后可见", Detail: &model.ArticleDetail{Content: "仅解锁后可见"}},
		{UID: "summary", Title: "摘要命中", Summary: term, Status: public, PostTime: now},
		{UID: "pinned-body", Title: "置顶回顾", Detail: &model.ArticleDetail{Content: term}, Status: pinned, PostTime: now},
		{UID: "locked-summary", Title: "加密摘要", Summary: term, Password: "locked", Status: pinned, PostTime: now},
		{UID: "locked-body", Title: "加密正文", Detail: &model.ArticleDetail{Content: term}, Password: "locked", Status: public, PostTime: now},
		{UID: "scheduled", Title: term, Status: pinned, PostTime: now.Add(time.Hour)},
		{UID: "draft", Title: term, Status: int8(mysql.ARTICLE_STATUS_DRAFT), PostTime: now},
		{UID: "page", Title: term, Type: model.ArticleTypePage, Status: public, PostTime: now},
		{UID: "wildcards", Title: "读者's 100 个 guide!", Status: public, PostTime: now},
	}
	repo := &mysql.ArticleDBRepo{}
	for i := range posts {
		if err := repo.Create(&posts[i]); err != nil {
			t.Fatal(err)
		}
	}
	keyword := "  " + term + "  "
	want := []string{"exact", "pinned-title", "second-title", "first-title", "older-title", "summary", "pinned-body"}
	for page := 1; page <= 5; page++ {
		const pageSize = 2
		pageInfo, matches, err := (&ArticleService{}).ArticleDisplayList(&ArticleDisplayListQueryParam{
			Keyword: &keyword, PageFindParam: mysql.PageFindParam{Page: page, PageSize: pageSize},
		})
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(matches))
		for _, match := range matches {
			got = append(got, match.UID)
			if match.UID == "second-title" && (!match.IsPasswordProtected || match.Summary != "" || match.Detail != nil || match.Password != "") {
				t.Fatal("locked title match must only expose its public preview")
			}
		}
		start := min((page-1)*pageSize, len(want))
		wantPage := want[start:min(start+pageSize, len(want))]
		if pageInfo.Total != int64(len(want)) || !slices.Equal(got, wantPage) {
			t.Errorf("page %d: total %d, matches %v; want total %d, matches %v", page, pageInfo.Total, got, len(want), wantPage)
		}
	}
}

func TestArticleDateFilterEndsAtLocalMidnightAcrossDST(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, day := range []string{"2025-03-09", "2025-11-02"} {
		end, err := parseArticleQueryDate(day, true, location)
		if err != nil {
			t.Fatal(err)
		}
		if got := end.Format("2006-01-02 15:04:05.000000000"); got != day+" 23:59:59.999999999" {
			t.Errorf("end of %s = %s", day, got)
		}
	}
}
