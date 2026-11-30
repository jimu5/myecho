package view

import (
	"html"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CloudyKit/jet/v6"

	"myecho/handler/api"
	"myecho/handler/rtype"
	"myecho/model"
)

func TestArticleInteractionTemplates(t *testing.T) {
	const author = `读者 "A&B"`
	const categoryName = "A & B+C"
	const content = "Only unlocked readers can see this paragraph."
	postTime := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	article := model.Article{
		BaseModel:   model.BaseModel{ID: 42, UpdatedAt: postTime.Add(time.Hour)},
		PostTime:    postTime,
		Detail:      &model.ArticleDetail{Content: content},
		Category:    &model.Category{Name: categoryName},
		CategoryUID: "books",
	}
	setupViewThemeTestDB(t)
	useViewSettings(t, nil)
	createViewTheme(t, "default", true, nil)
	vars := make(jet.VarMap)
	for key, value := range respToMap(nil, article) {
		vars.Set(key, value)
	}
	vars.Set("HasArticleNeighbors", false)
	vars.Set("RelatedArticles", []model.Article{})
	vars.Set("CommentReplies", commentReplies)
	vars.Set("RequestTimeDuration", "")
	templates := jet.NewSet(jet.NewOSFileSystemLoader(filepath.Join("..", "..", "views")))
	check := func(t *testing.T, name string, present, absent []string) string {
		t.Helper()
		tmpl, err := templates.GetTemplate(name)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		if err := tmpl.Execute(&out, vars, nil); err != nil {
			t.Fatal(err)
		}
		for _, want := range present {
			if !strings.Contains(out.String(), want) {
				t.Errorf("rendered %s missing %q", name, want)
			}
		}
		for _, unwanted := range absent {
			if strings.Contains(out.String(), unwanted) {
				t.Errorf("rendered %s contains %q", name, unwanted)
			}
		}
		return out.String()
	}
	t.Run("article", func(t *testing.T) {
		vars.Set("Comments", []rtype.CommentResponse{{ID: 17, AuthorName: author, Replies: []rtype.CommentResponse{}}})
		vars.Set("IsAllowComment", true)
		check(t, "article", []string{
			`method="post" action="/api/articles/42/comments"`,
			`<button type="submit" disabled>提交评论</button>`,
			`<noscript><p>请启用 JavaScript 后提交评论。</p></noscript>`,
			`data-parent-id="17" data-author-name="` + html.EscapeString(author) + `"`,
			`category_uid=books&amp;category_name=` + url.QueryEscape(categoryName),
			content,
		}, []string{`class="comment-replies"`, `class="article-related"`, "更新于"})
	})
	t.Run("nested replies", func(t *testing.T) {
		comments := api.BuildCommentTree([]rtype.CommentResponse{
			{ID: 17, AuthorName: author, Content: "First comment"},
			{ID: 18, ParentID: 17, AuthorName: "River", Content: "First reply"},
			{ID: 19, ParentID: 18, AuthorName: "Cloud", Content: "Moderator follow-up"},
			{ID: 20, ParentID: 17, AuthorName: "Sea", Content: "Second reply"},
		})
		vars.Set("Comments", comments)
		vars.Set("IsAllowComment", true)
		rendered := check(t, "article", []string{
			`href="#comment-17">@` + html.EscapeString(author) + `</a>`,
			`href="#comment-18">@River</a>`,
			`data-parent-id="19" data-author-name="Cloud"`,
		}, nil)
		if strings.Count(rendered, `class="comment-replies"`) != 1 {
			t.Fatal("descendants must share one indented group")
		}
		last := -1
		for _, content := range []string{"First comment", "First reply", "Moderator follow-up", "Second reply"} {
			offset := strings.Index(rendered, content)
			if offset <= last {
				t.Fatalf("missing or out-of-order comment %q", content)
			}
			last = offset
		}
	})
	t.Run("closed comments", func(t *testing.T) {
		vars.Set("Comments", []rtype.CommentResponse{})
		vars.Set("IsAllowComment", false)
		updated := article
		updated.UpdatedAt = postTime.AddDate(0, 0, 1)
		updated.Category = nil
		vars.Set("Data", updated)
		check(t, "article", []string{"本文未开放评论。", "更新于 2026年3月11日"}, []string{`id="comment_form"`, `class="comment-empty"`, `class="article-taxonomy"`})
	})
	t.Run("password", func(t *testing.T) {
		check(t, "article_password", []string{
			`method="post" action="/api/articles/42/password"`,
			`<button type="submit" disabled>解锁阅读</button>`,
			`<noscript><p>请启用 JavaScript 后验证访问密码。</p></noscript>`,
			`aria-describedby="password-status"`,
			`id="password-status" role="status"`,
		}, []string{content})
	})
}
