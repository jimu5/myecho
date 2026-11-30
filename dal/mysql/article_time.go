package mysql

import (
	"time"

	"gorm.io/gorm"
)

var displayableArticleStatuses = []ArticleStatus{ARTILCE_STATUS_PUBLIC, ARTICLE_STATUS_TOP}

// SQLite stores a timestamp with its original offset. Convert the whole second
// to UTC separately so SQLite's millisecond rounding cannot erase nanoseconds.
func ArticlePostTimeSQL(db *gorm.DB) string {
	if db.Dialector.Name() != "sqlite" {
		return "articles.post_time"
	}
	return `(datetime(substr(articles.post_time, 1, 19),
		CASE substr(substr(articles.post_time, 20), -6, 1)
			WHEN '+' THEN '-' || substr(articles.post_time, -5)
			WHEN '-' THEN '+' || substr(articles.post_time, -5)
			ELSE '+00:00' END) ||
		substr(printf('%.9f', '0' || substr(articles.post_time, 20)), 2))`
}

func ArticlePostTimeBound(db *gorm.DB, value time.Time) any {
	if db.Dialector.Name() == "sqlite" {
		return value.UTC().Format("2006-01-02 15:04:05.000000000")
	}
	return value
}

func NewestArticleOrder(db *gorm.DB) string {
	return ArticlePostTimeSQL(db) + " DESC, articles.id DESC"
}

func PublishedArticles(db *gorm.DB) *gorm.DB {
	return db.Where("articles.status IN ? AND "+ArticlePostTimeSQL(db)+" <= ?",
		displayableArticleStatuses, ArticlePostTimeBound(db, time.Now()))
}
