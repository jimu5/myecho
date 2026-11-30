package mysql

import (
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPublicArticleSearchBindsPostgresKeyword(t *testing.T) {
	pg, err := gorm.Open(postgres.Open("host=localhost dbname=myecho"), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pg.DB()
	if err != nil {
		t.Fatal(err)
	}
	previous := db
	db = pg
	t.Cleanup(func() {
		db = previous
		_ = pool.Close()
	})

	var sql string
	var keywordArgs []string
	err = pg.Callback().Query().After("gorm:query").Register("test:capture_search", func(tx *gorm.DB) {
		sql = tx.Statement.SQL.String()
		for _, arg := range tx.Statement.Vars {
			if value, ok := arg.(string); ok {
				keywordArgs = append(keywordArgs, value)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	keyword := "O'Reilly 100%_!"
	_, err = (&ArticleDBRepo{}).SearchDisplayable(&PageFindParam{Page: 2, PageSize: 2}, ArticleCommonQueryParam{Keyword: &keyword})
	if err != nil {
		t.Fatal(err)
	}
	const pattern = "%O'Reilly 100!%!_!!%"
	if !slices.Equal(keywordArgs, []string{pattern, pattern, pattern, keyword, pattern, pattern}) {
		t.Errorf("keyword arguments = %q", keywordArgs)
	}
	if strings.Contains(sql, keyword) || strings.Contains(sql, "?") ||
		!strings.Contains(sql, "ORDER BY CASE") || !strings.Contains(sql, "LOWER(articles.title) = LOWER($") {
		t.Errorf("expected parameterized PostgreSQL search ordering: %s", sql)
	}
	if !strings.Contains(sql, "articles.post_time <= $") || !strings.Contains(sql, "articles.post_time DESC, articles.id DESC") || strings.Contains(sql, "datetime(") {
		t.Errorf("expected native PostgreSQL timestamp comparison and ordering: %s", sql)
	}
}
