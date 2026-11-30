package view

import (
	"maps"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CloudyKit/jet/v6"
	"github.com/gofiber/fiber/v2"

	"myecho/dal/cache"
	"myecho/dal/mysql"
	"myecho/model"
	"myecho/service"
)

func TestReaderListsRenderResultsAndRecoveryActions(t *testing.T) {
	templates := jet.NewSet(jet.NewOSFileSystemLoader(filepath.Join("..", "..", "views")))
	empty := []service.ArticlePreview{}
	const name = "Go & C++"
	articles := []service.ArticlePreview{service.PublicArticlePreview(mysql.ArticleModel{
		Title: "阅读测试", Slug: "reading", Summary: "普通文章摘要",
		CategoryUID: "books", Category: &model.Category{Name: name},
	})}
	locked := []service.ArticlePreview{service.PublicArticlePreview(mysql.ArticleModel{
		BaseModel: model.BaseModel{ID: 42}, Title: "加密文章", Password: "fixture", Summary: "私密文章摘要",
	})}
	for _, tc := range []struct {
		scenario, template string
		data               any
		want               []string
		absent             string
	}{
		{"empty home", "index", Pagination{PageData: empty},
			[]string{"还没有公开文章", `class="empty-state-action" href="/rss.xml"`}, `class="pagination"`},
		{"no matches", "index", Pagination{PageData: empty, FilterLabel: "关键词“查询”", Keyword: "查询", SearchFilters: map[string]string{"tag_name": name}},
			[]string{"0 篇文章", "没有找到匹配的文章", `value="查询"`, `name="tag_name" value="Go &amp; C++"`, `class="empty-state-action" href="/"`}, `class="pagination"`},
		{"no matches within tag", "index", Pagination{PageData: empty, FilterLabel: "所选标签", Keyword: name, SiteSearchURL: "/?keyword=" + url.QueryEscape(name)},
			[]string{"<h1>搜索结果</h1>", "当前筛选范围内没有匹配的文章", `href="/?keyword=Go+%26+C%2B%2B">在全站搜索此关键词</a>`}, "查看全部文章"},
		{"past last page", "index", Pagination{PageData: empty, PageInfo: PageInfoResp{Total: 2, Page: 99, TotalPages: 2, First: "/?tag_uid=books"}},
			[]string{"这一页没有文章", `href="/?tag_uid=books">返回第一页`}, "第 99 / 2 页"},
		{"results", "index", Pagination{PageData: articles, PageInfo: PageInfoResp{Total: 2, Page: 1, TotalPages: 2, Next: "/?page=2"}},
			[]string{`href="/posts/reading" aria-label="阅读全文：阅读测试"`, "普通文章摘要", "category_name=" + url.QueryEscape(name), `rel="next"`, "第 1 / 2 页"}, `class="empty-state"`},
		{"password required", "index", Pagination{PageData: locked, PageInfo: PageInfoResp{Total: 1}},
			[]string{`href="/articles/42" aria-label="输入密码阅读：加密文章">输入密码阅读</a>`}, "私密文章摘要"},
		{"categories", "category", []*service.Category{}, []string{"还没有分类", "查看最近文章"}, `class="category-count"`},
		{"tags", "tags", []TagArchiveItem{}, []string{"还没有标签", "查看最近文章"}, "?tag_uid="},
		{"archive", "archive", []ArchiveGroup{}, []string{"还没有归档", "查看最近文章"}, `class="archive-group"`},
		{"links", "link", []*mysql.LinkModel{}, []string{"还没有友链", "查看最近文章"}, `class="link-card"`},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			tmpl, err := templates.GetTemplate(tc.template)
			if err != nil {
				t.Fatal(err)
			}
			vars := make(jet.VarMap)
			vars.Set("Data", tc.data)
			vars.Set("Theme", (*mysql.ThemeModel)(nil))
			vars.Set("SiteLogo", "")
			vars.Set("NavigationStaticPages", []*service.StaticPage{})
			vars.Set("SiteSocialLinks", []string(nil))
			vars.Set("Settings", &cache.MysqlSettingMap{})
			vars.Set("Meta", PageMeta{})
			vars.Set("CurrentYear", 2026)
			vars.Set("RequestTimeDuration", "")
			var out strings.Builder
			if err := tmpl.Execute(&out, vars, nil); err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("rendered %s missing %q", tc.template, want)
				}
			}
			if strings.Contains(out.String(), tc.absent) {
				t.Errorf("rendered %s contains %q", tc.template, tc.absent)
			}
		})
	}
}

func TestReaderSearchKeepsFilterContextWhenNavigating(t *testing.T) {
	setupViewThemeTestDB(t)
	useViewSettings(t, nil)
	views := &spyViews{}
	app := fiber.New(fiber.Config{Views: views})
	app.Get("/", ArticleDisplayList)

	query := url.Values{"keyword": {"earlier", "Go ?"}, "tag_uid": {"earlier-tag", "tools"}, "tag_name": {"Go & C++"}, "page": {"3"}, "page_size": {"5"}, "extra": {"1"}}
	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/?"+query.Encode(), nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	list := views.data.(fiber.Map)["Data"].(Pagination)
	wantFilters := map[string]string{"tag_uid": "tools", "tag_name": "Go & C++", "page_size": "5"}
	if list.Keyword != "Go ?" || !maps.Equal(list.SearchFilters, wantFilters) {
		t.Errorf("keyword = %q, filters = %v", list.Keyword, list.SearchFilters)
	}
	if list.SiteSearchURL != "/?keyword=Go+%3F" {
		t.Errorf("site search URL = %q", list.SiteSearchURL)
	}
	query.Del("page")
	if want := "/?" + query.Encode(); list.PageInfo.First != want {
		t.Errorf("first page = %q, want %q", list.PageInfo.First, want)
	}
}
