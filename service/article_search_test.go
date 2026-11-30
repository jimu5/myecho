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

func TestArticleDateFilterUsesLocalCalendarBoundaries(t *testing.T) {
	for _, test := range []struct{ location, date, start, nextStart string }{
		{"America/Santiago", "2024-09-07", "2024-09-07T04:00:00Z", "2024-09-08T04:00:00Z"},
		{"America/Santiago", "2024-09-08", "2024-09-08T04:00:00Z", "2024-09-09T03:00:00Z"},
		{"Africa/Cairo", "2025-04-25", "2025-04-24T22:00:00Z", "2025-04-25T21:00:00Z"},
		{"America/Havana", "2024-11-03", "2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		{"America/New_York", "2025-03-09", "2025-03-09T05:00:00Z", "2025-03-10T04:00:00Z"},
		{"America/New_York", "2025-11-02", "2025-11-02T04:00:00Z", "2025-11-03T05:00:00Z"},
		{"Asia/Shanghai", "2026-12-01", "2026-11-30T16:00:00Z", "2026-12-01T16:00:00Z"},
		{"Pacific/Apia", "2011-12-30", "2011-12-30T10:00:00Z", "2011-12-30T10:00:00Z"},
	} {
		t.Run(test.location+"/"+test.date, func(t *testing.T) {
			location, err := time.LoadLocation(test.location)
			if err != nil {
				t.Fatal(err)
			}
			start, err := parseArticleQueryDate(test.date, false, location)
			if err != nil {
				t.Fatal(err)
			}
			end, err := parseArticleQueryDate(test.date, true, location)
			if err != nil {
				t.Fatal(err)
			}
			if start.UTC().Format(time.RFC3339Nano) != test.start || end.Add(time.Nanosecond).UTC().Format(time.RFC3339Nano) != test.nextStart {
				t.Errorf("local interval [%s, %s] does not match UTC interval [%s, %s)", start, end, test.start, test.nextStart)
			}
		})
	}
}

func TestArticleDateFilterPreservesExplicitTimes(t *testing.T) {
	location := time.FixedZone("UTC+8", 8*60*60)
	want := time.Date(2024, 9, 8, 4, 0, 0, 123, time.UTC)
	for _, input := range []string{"2024-09-08T04:00:00.000000123Z", "2024-09-08 12:00:00.000000123"} {
		got, err := parseArticleQueryDate(input, true, location)
		if err != nil || got == nil || !got.Equal(want) {
			t.Errorf("date_to %q = %v, error = %v, want %v", input, got, err, want)
		}
	}
}
