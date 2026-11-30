package mysql

import (
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"myecho/model"
	"myecho/utils"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type ArticleDBRepo struct {
}

type ArticleModel model.Article

const articleRevisionLimit = 20

func (ArticleModel) TableName() string {
	return "articles"
}
func (article *ArticleModel) BeforeCreate(tx *gorm.DB) error {
	if len(article.UID) == 0 {
		article.UID = utils.GenUID20()
	}
	if err := article.prepareArticleFields(tx); err != nil {
		return err
	}
	if article.Detail != nil {
		if len(article.Detail.UID) == 0 {
			uid := utils.GenUID20()
			article.Detail.UID = article.UID + "_" + uid
		}
	}
	// TODO: 根据文章内容生成统计信息 https://github.com/mdigger/goldmark-stats info.Chars, info.Duration(400), 使用协程加版本锁
	return nil
}

func (article *ArticleModel) AfterCreate(tx *gorm.DB) error {
	if err := article.AddCategoryCount(tx); err != nil {
		return err
	}
	return nil
}

func (article *ArticleModel) BeforeUpdate(tx *gorm.DB) error {
	if article.ID == 0 {
		return nil
	}
	if err := article.prepareArticleFields(tx); err != nil {
		return err
	}
	if err := article.ReduceCategoryCount(tx); err != nil {
		return err
	}
	return nil
}

func (article *ArticleModel) prepareArticleFields(tx *gorm.DB) error {
	if article.Type == 0 {
		article.Type = model.ArticleTypePost
	}
	if !model.IsValidArticleType(article.Type) {
		article.Type = model.ArticleTypePost
	}
	article.ContentFormat = model.NormalizeArticleContentFormat(article.ContentFormat)
	if !model.IsValidArticleContentFormat(article.ContentFormat) {
		article.ContentFormat = model.ArticleContentFormatMarkdown
	}
	baseSlug := normalizeArticleSlug(article.Slug)
	if baseSlug == "" {
		baseSlug = normalizeArticleSlug(article.Title)
	}
	if baseSlug == "" {
		baseSlug = "post-" + article.UID
	}
	slug, err := uniqueArticleSlug(tx, baseSlug, article.Type, article.ID)
	if err != nil {
		return err
	}
	article.Slug = slug
	return nil
}

func normalizeArticleSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && builder.Len() > 0 {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

func uniqueArticleSlug(tx *gorm.DB, base string, articleType model.ArticleType, excludeID uint) (string, error) {
	slug := base
	for i := 2; ; i++ {
		var count int64
		query := tx.Model(&ArticleModel{}).Where("slug = ? AND type = ?", slug, articleType)
		if excludeID != 0 {
			query = query.Where("id <> ?", excludeID)
		}
		if err := query.Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			redirectQuery := tx.Model(&model.ArticleSlugRedirect{}).
				Where("slug = ? AND type = ?", slug, articleType)
			if excludeID != 0 {
				redirectQuery = redirectQuery.Where("article_uid <> (SELECT uid FROM articles WHERE id = ?)", excludeID)
			}
			if err := redirectQuery.Count(&count).Error; err != nil {
				return "", err
			}
		}
		if count == 0 {
			return slug, nil
		}
		slug = base + "-" + strconv.Itoa(i)
	}
}

func (article *ArticleModel) AfterUpdate(tx *gorm.DB) error {
	if article.ID == 0 {
		return nil
	}
	if err := article.AddCategoryCount(tx); err != nil {
		return err
	}
	return nil
}

func (article *ArticleModel) BeforeDelete(tx *gorm.DB) error {
	if err := article.ReduceCategoryCount(tx); err != nil {
		return err
	}
	return nil
}

func (article *ArticleModel) AddCategoryCount(tx *gorm.DB) error {
	if isCategoryCountedArticle(article.Status, article.Type) && len(article.CategoryUID) != 0 {
		return tx.Model(&CategoryModel{}).Where("uid = ?", article.CategoryUID).Update("count", gorm.Expr("count + 1")).Error
	}
	return nil
}

func (article *ArticleModel) ReduceCategoryCount(tx *gorm.DB) error {
	oldArticle, err := articleRepo.TXGet(tx, article.ID)
	if err != nil {
		return err
	}
	if isCategoryCountedArticle(oldArticle.Status, oldArticle.Type) && len(oldArticle.CategoryUID) != 0 {
		return tx.Model(&CategoryModel{}).Where("uid = ?", oldArticle.CategoryUID).
			Update("count", gorm.Expr("CASE WHEN count > 0 THEN count - 1 ELSE 0 END")).Error
	}
	return nil
}

func isCategoryCountedArticle(status int8, articleType model.ArticleType) bool {
	return articleType == model.ArticleTypePost &&
		(status == int8(ARTILCE_STATUS_PUBLIC) || status == int8(ARTICLE_STATUS_TOP))
}

type (
	ArticleStatus int8
)

const (
	ARTILCE_STATUS_PUBLIC ArticleStatus = iota + 1
	ARTICLE_STATUS_TOP
	ARTICLE_STATUS_PRIVATE
	ARTICLE_STATUS_DRAFT
	ARTICLE_STATUS_WAIT_REVIEW
	ARTICLE_STATUS_RECYCLE
)

type ArticleCommonQueryParam struct {
	CategoryUID            *string
	Status                 *ArticleStatus
	Type                   *model.ArticleType
	Keyword                *string
	TagUID                 *string
	DateFrom               *time.Time
	DateTo                 *time.Time
	SearchProtectedContent bool
}

type PageFindArticleByNotStatusParam struct {
	ArticleCommonQueryParam
}

func (p ArticleCommonQueryParam) SearchTerm() string {
	if p.Keyword == nil {
		return ""
	}
	return strings.TrimSpace(*p.Keyword)
}

const articleUnlocked = "COALESCE(articles.password, '') = ''"

func publicSearchLike(db *gorm.DB) string {
	if db.Dialector.Name() == "postgres" {
		return " ILIKE ? ESCAPE '!'"
	}
	return " LIKE ? ESCAPE '!'"
}

var articleSearchEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func publicSearchPattern(term string) string {
	return "%" + articleSearchEscaper.Replace(term) + "%"
}

func (a *ArticleDBRepo) preCreateQuerySQL(db *gorm.DB, param ArticleCommonQueryParam) (*gorm.DB, error) {
	SqlPrefix := make([]string, 0)
	SqlValue := make([]interface{}, 0)
	if param.TagUID != nil && len(*param.TagUID) != 0 {
		db = db.Joins("JOIN article_tags ON article_tags.article_uid = articles.uid AND article_tags.tag_uid = ?", *param.TagUID)
	}
	if param.CategoryUID != nil && len(*param.CategoryUID) != 0 {
		sql := "category_uid in (?)"
		allUID := make([]string, 0)
		allUID = append(allUID, *param.CategoryUID)
		fatherUIDs, err := categoryRepo.GetAllChildrenUID(*param.CategoryUID)
		if err != nil {
			return nil, err
		}
		allUID = append(allUID, fatherUIDs...)
		SqlPrefix = append(SqlPrefix, sql)
		SqlValue = append(SqlValue, allUID)
	}
	if param.Status != nil {
		sql := "status = ?"
		SqlPrefix = append(SqlPrefix, sql)
		SqlValue = append(SqlValue, *param.Status)
	}
	if param.Type != nil {
		sql := "type = ?"
		SqlPrefix = append(SqlPrefix, sql)
		SqlValue = append(SqlValue, *param.Type)
	}
	if term := param.SearchTerm(); term != "" {
		pattern := "%" + term + "%"
		match := "(title LIKE ? OR summary LIKE ? OR EXISTS (SELECT 1 FROM article_details WHERE article_details.uid = articles.detail_uid AND article_details.content LIKE ?))"
		if !param.SearchProtectedContent {
			pattern = publicSearchPattern(term)
			like := publicSearchLike(db)
			match = "(articles.title" + like + " OR (" + articleUnlocked + " AND (articles.summary" + like + ` OR EXISTS (
				SELECT 1 FROM article_details WHERE article_details.uid = articles.detail_uid
				AND article_details.content` + like + "))))"
		}
		SqlPrefix = append(SqlPrefix, match)
		SqlValue = append(SqlValue, pattern, pattern, pattern)
	}
	if param.DateFrom != nil {
		SqlPrefix = append(SqlPrefix, ArticlePostTimeSQL(db)+" >= ?")
		SqlValue = append(SqlValue, ArticlePostTimeBound(db, *param.DateFrom))
	}
	if param.DateTo != nil {
		SqlPrefix = append(SqlPrefix, ArticlePostTimeSQL(db)+" <= ?")
		SqlValue = append(SqlValue, ArticlePostTimeBound(db, *param.DateTo))
	}
	return db.Where(strings.Join(SqlPrefix, queryAND), SqlValue...), nil
}

func (a *ArticleDBRepo) Create(article *ArticleModel) error {
	return db.Model(&ArticleModel{}).Create(article).Error
}

func (a *ArticleDBRepo) TXGet(tx *gorm.DB, id uint) (ArticleModel, error) {
	var oldArticle ArticleModel
	err := tx.Model(&ArticleModel{}).Where("id = ?", id).First(&oldArticle).Error
	return oldArticle, err
}

func (a *ArticleDBRepo) PageFindAll(param *PageFindParam, _ *struct{}) ([]*ArticleModel, error) {
	result := make([]*ArticleModel, 0)
	err := preloadArticleListAssociations(db.Model(&ArticleModel{}).Scopes(Paginate(param))).
		Order(NewestArticleOrder(db)).Find(&result).Error
	return result, err
}

func (a *ArticleDBRepo) PageFindByCommonParam(param *PageFindParam, queryParam ArticleCommonQueryParam) ([]*ArticleModel, error) {
	result := make([]*ArticleModel, 0)
	d := preloadArticleListAssociations(db.Model(&ArticleModel{}).Scopes(Paginate(param)))
	querySqlDB, err := a.preCreateQuerySQL(d, queryParam)
	if err != nil {
		return nil, err
	}
	err = querySqlDB.Order(NewestArticleOrder(db)).Find(&result).Error
	return result, err
}

func (a *ArticleDBRepo) PageFindByNotVisibility(param *PageFindParam, queryParam PageFindArticleByNotStatusParam) ([]*ArticleModel, error) {
	result := make([]*ArticleModel, 0)
	d := preloadArticleListAssociations(db.Model(&ArticleModel{}).Scopes(Paginate(param)))
	originStatus := queryParam.ArticleCommonQueryParam.Status
	queryParam.ArticleCommonQueryParam.Status = nil
	querySqlDB, err := a.preCreateQuerySQL(d, queryParam.ArticleCommonQueryParam)
	if err != nil {
		return nil, err
	}
	err = querySqlDB.Where("status is null OR status <> ?", originStatus).Order(NewestArticleOrder(db)).Find(&result).Error
	return result, err
}

func preloadArticleListAssociations(query *gorm.DB) *gorm.DB {
	return query.Preload("Author").Preload("Category").Preload("Tags")
}

func (a *ArticleDBRepo) CountAll(queryParam ArticleCommonQueryParam) (int64, error) {
	var total int64
	d := db.Model(&ArticleModel{})
	querySqlDB, err := a.preCreateQuerySQL(d, queryParam)
	if err != nil {
		return 0, err
	}
	err = querySqlDB.Count(&total).Error
	return total, err
}

func (a *ArticleDBRepo) displayableQuery(queryParam ArticleCommonQueryParam) (*gorm.DB, error) {
	queryParam.Status = nil
	queryParam.SearchProtectedContent = false
	now := time.Now()
	if queryParam.DateTo == nil || queryParam.DateTo.After(now) {
		queryParam.DateTo = &now
	}
	query := db.Model(&ArticleModel{}).Where("articles.status IN ?", displayableArticleStatuses)
	return a.preCreateQuerySQL(query, queryParam)
}

func (a *ArticleDBRepo) CountDisplayable(queryParam ArticleCommonQueryParam) (int64, error) {
	var total int64
	query, err := a.displayableQuery(queryParam)
	if err != nil {
		return 0, err
	}
	err = query.Count(&total).Error
	return total, err
}

func (a *ArticleDBRepo) SearchDisplayable(page *PageFindParam, queryParam ArticleCommonQueryParam) ([]*ArticleModel, error) {
	query, err := a.displayableQuery(queryParam)
	if err != nil {
		return nil, err
	}
	term := queryParam.SearchTerm()
	pattern := publicSearchPattern(term)
	like := publicSearchLike(db)
	order := gorm.Expr(`CASE
		WHEN LOWER(articles.title) = LOWER(?) THEN 0
		WHEN articles.title`+like+` THEN 1
		WHEN `+articleUnlocked+" AND articles.summary"+like+` THEN 2
		ELSE 3 END, articles.status DESC, `+NewestArticleOrder(db), term, pattern, pattern)
	var articles []*ArticleModel
	err = preloadArticleListAssociations(query).Clauses(clause.OrderBy{Expression: order}).
		Scopes(Paginate(page)).Find(&articles).Error
	return articles, err
}

func (a *ArticleDBRepo) Update(article *ArticleModel) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var original ArticleModel
		if err := tx.Model(&ArticleModel{}).
			Preload("Detail").
			First(&original, article.ID).Error; err != nil {
			return err
		}
		if err := createArticleRevision(tx, &original); err != nil {
			return err
		}
		if article.Detail != nil {
			if article.DetailUID == "" {
				article.Detail.UID = utils.GenUID20()
				article.DetailUID = article.Detail.UID
				if err := tx.Create(article.Detail).Error; err != nil {
					return err
				}
			} else if err := tx.Model(&model.ArticleDetail{}).Where("uid = ?", article.DetailUID).Update("content", article.Detail.Content).Error; err != nil {
				return err
			}
		}
		if article.Tags != nil {
			if err := tx.Model(article).Association("Tags").Replace(article.Tags); err != nil {
				return err
			}
		}
		if err := tx.Model(article).Omit("User", "Tags", "Detail").Updates(article).Error; err != nil {
			return err
		}
		if original.Slug == article.Slug && original.Type == article.Type {
			return nil
		}
		if err := tx.Where("article_uid = ? AND slug = ? AND type = ?", article.UID, article.Slug, article.Type).
			Delete(&model.ArticleSlugRedirect{}).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.ArticleSlugRedirect{
			ArticleUID: original.UID,
			Slug:       original.Slug,
			Type:       original.Type,
		}).Error
	})
}

func createArticleRevision(tx *gorm.DB, article *ArticleModel) error {
	revision := model.ArticleRevision{
		ArticleID:      article.ID,
		Title:          article.Title,
		Slug:           article.Slug,
		Type:           article.Type,
		ContentFormat:  article.ContentFormat,
		Summary:        article.Summary,
		SEOTitle:       article.SEOTitle,
		SEODescription: article.SEODescription,
		ShareImage:     article.ShareImage,
	}
	if article.Detail != nil {
		revision.Content = article.Detail.Content
	}
	if err := tx.Create(&revision).Error; err != nil {
		return err
	}
	var expiredIDs []uint
	if err := tx.Model(&model.ArticleRevision{}).
		Where("article_id = ?", article.ID).
		Order("id desc").
		Offset(articleRevisionLimit).
		Pluck("id", &expiredIDs).Error; err != nil {
		return err
	}
	if len(expiredIDs) == 0 {
		return nil
	}
	return tx.Where("id IN ?", expiredIDs).Delete(&model.ArticleRevision{}).Error
}

func (a *ArticleDBRepo) FindByID(id uint) (ArticleModel, error) {
	result := ArticleModel{}
	err := db.Model(&ArticleModel{}).Preload(clause.Associations).First(&result, id).Error
	return result, err
}

func (a *ArticleDBRepo) FindBySlug(slug string, articleType model.ArticleType) (ArticleModel, error) {
	result := ArticleModel{}
	err := db.Model(&ArticleModel{}).Preload(clause.Associations).
		Where("slug = ? AND type = ?", slug, articleType).
		First(&result).Error
	return result, err
}

func (a *ArticleDBRepo) FindByRedirectSlug(slug string, articleType model.ArticleType) (ArticleModel, error) {
	var redirect model.ArticleSlugRedirect
	if err := db.Where("slug = ? AND type = ?", slug, articleType).First(&redirect).Error; err != nil {
		return ArticleModel{}, err
	}
	var article ArticleModel
	err := db.Model(&ArticleModel{}).Preload(clause.Associations).
		Where("uid = ?", redirect.ArticleUID).
		First(&article).Error
	return article, err
}

func (a *ArticleDBRepo) ListRevisions(articleID uint) ([]model.ArticleRevision, error) {
	revisions := make([]model.ArticleRevision, 0)
	err := db.Where("article_id = ?", articleID).
		Order("id desc").
		Limit(articleRevisionLimit).
		Find(&revisions).Error
	return revisions, err
}

func (a *ArticleDBRepo) FindRevision(articleID, revisionID uint) (model.ArticleRevision, error) {
	var revision model.ArticleRevision
	err := db.Where("article_id = ? AND id = ?", articleID, revisionID).First(&revision).Error
	return revision, err
}

func (a *ArticleDBRepo) FindPostNeighbors(article *ArticleModel) (*ArticleModel, *ArticleModel, error) {
	if article == nil || article.ID == 0 || article.Type != model.ArticleTypePost {
		return nil, nil, nil
	}
	postTime := ArticlePostTimeSQL(db)
	bound := ArticlePostTimeBound(db, article.PostTime)
	query := func() *gorm.DB {
		return db.Model(&ArticleModel{}).Scopes(PublishedArticles).
			Select("id", "title", "slug", "type", "post_time").
			Where("type = ?", model.ArticleTypePost)
	}

	var previous ArticleModel
	err := query().
		Where("("+postTime+", articles.id) < (?, ?)", bound, article.ID).
		Order(NewestArticleOrder(db)).
		First(&previous).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, err
	}
	var previousPtr *ArticleModel
	if err == nil {
		previousPtr = &previous
	}

	var next ArticleModel
	err = query().
		Where("("+postTime+", articles.id) > (?, ?)", bound, article.ID).
		Order(postTime + " ASC, articles.id ASC").
		First(&next).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, err
	}
	if err != nil {
		return previousPtr, nil, nil
	}
	return previousPtr, &next, nil
}

func (a *ArticleDBRepo) FindRelatedPosts(article *ArticleModel, limit int) ([]*ArticleModel, error) {
	result := make([]*ArticleModel, 0)
	if article == nil || article.ID == 0 || article.Type != model.ArticleTypePost || limit < 1 {
		return result, nil
	}
	conditions := make([]string, 0, 2)
	values := make([]interface{}, 0, 2)
	if article.CategoryUID != "" {
		conditions = append(conditions, "category_uid = ?")
		values = append(values, article.CategoryUID)
	}
	tagUIDs := make([]string, 0, len(article.Tags))
	for _, tag := range article.Tags {
		tagUIDs = append(tagUIDs, tag.UID)
	}
	if len(tagUIDs) > 0 {
		conditions = append(conditions, "uid IN (SELECT article_uid FROM article_tags WHERE tag_uid IN ?)")
		values = append(values, tagUIDs)
	}
	if len(conditions) == 0 {
		return result, nil
	}
	err := preloadArticleListAssociations(db.Model(&ArticleModel{})).Scopes(PublishedArticles).
		Where("id <> ? AND type = ?", article.ID, model.ArticleTypePost).
		Where("("+strings.Join(conditions, " OR ")+")", values...).
		Order(NewestArticleOrder(db)).
		Limit(limit).
		Find(&result).Error
	return result, err
}

func (a *ArticleDBRepo) DeleteByID(id uint) error {
	return a.BatchDelete([]uint{id})
}

func (a *ArticleDBRepo) BatchDelete(ids []uint) error {
	return a.mutateBatch(ids, func(tx *gorm.DB, article *ArticleModel) error {
		for _, deletion := range []struct {
			query *gorm.DB
			value interface{}
		}{
			{tx.Where("article_id = ?", article.ID), &model.ArticleRevision{}},
			{tx.Where("article_uid = ?", article.UID), &model.ArticleSlugRedirect{}},
			{tx.Where("article_uid = ?", article.UID), &model.ArticleDailyStat{}},
		} {
			if err := deletion.query.Delete(deletion.value).Error; err != nil {
				return err
			}
		}
		if err := tx.Unscoped().Where("article_uid = ?", article.UID).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM article_tags WHERE article_uid = ?", article.UID).Error; err != nil {
			return err
		}
		if err := requireAffectedRow(tx.Delete(article)); err != nil {
			return err
		}
		return tx.Where("uid = ?", article.DetailUID).Delete(&model.ArticleDetail{}).Error
	})
}

func (a *ArticleDBRepo) AddReadCountByID(id uint, addCount uint) error {
	result := db.Model(&ArticleModel{}).Where("id = ?", id).Update("read_count", gorm.Expr("read_count + ?", addCount))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (a *ArticleDBRepo) RecordPublicView(article *ArticleModel) error {
	if article == nil || article.ID == 0 || article.UID == "" {
		return gorm.ErrRecordNotFound
	}
	return db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&ArticleModel{}).
			Where("id = ?", article.ID).
			Update("read_count", gorm.Expr("read_count + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		stat := model.ArticleDailyStat{
			ArticleUID: article.UID,
			Date:       time.Now().Format("2006-01-02"),
			Views:      1,
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "article_uid"}, {Name: "date"}},
			DoUpdates: clause.Assignments(map[string]interface{}{"views": gorm.Expr("article_daily_stats.views + 1")}),
		}).Create(&stat).Error
	})
}

func (a *ArticleDBRepo) BatchUpdateStatus(ids []uint, status ArticleStatus) error {
	return a.mutateBatch(ids, func(tx *gorm.DB, article *ArticleModel) error {
		return requireAffectedRow(tx.Model(article).Update("status", int8(status)))
	})
}

func (a *ArticleDBRepo) mutateBatch(ids []uint, mutate func(*gorm.DB, *ArticleModel) error) error {
	if len(ids) == 0 {
		return nil
	}
	// Take row locks in the same order for overlapping batches.
	orderedIDs := slices.Clone(ids)
	slices.Sort(orderedIDs)
	return db.Transaction(func(tx *gorm.DB) error {
		for _, id := range slices.Compact(orderedIDs) {
			article, err := a.TXGet(tx.Clauses(clause.Locking{Strength: "UPDATE"}), id)
			if err != nil {
				return err
			}
			if err := mutate(tx, &article); err != nil {
				return err
			}
		}
		return nil
	})
}
