package ticket

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sadmachine/asanamate/internal/asana"
)

func sample() Ticket {
	due, cpa := "2026-10-01", "CPA-2491"
	return Ticket{
		Task: asana.Task{
			GID: "1", Name: "Fix \x1b[31mlogin\u009b", PermalinkURL: "https://app.asana.com/t/1", DueOn: &due,
			Memberships:  []asana.Membership{{Project: asana.Ref{GID: "p", Name: "Web"}, Section: &asana.Ref{Name: "Doing"}}},
			CustomFields: []asana.CustomField{{Name: "CPA", DisplayValue: &cpa}, {Name: "Branch Name ", DisplayValue: nil}},
			HTMLNotes:    "<body>Use <strong>SSO</strong>.</body>",
		},
		Comments:    []asana.Story{{CreatedAt: "2026-09-20T10:00:00Z", CreatedBy: &asana.Ref{Name: "Sam"}, HTMLText: "<body>Looks good</body>"}},
		Attachments: []asana.Attachment{{Name: "shot.png", PermanentURL: "https://app.asana.com/a/1"}},
		Subtasks:    []asana.Task{{Name: "Write test", Completed: true}},
	}
}

// utc renders local times in UTC for the test, so expected times hold in
// any time zone. It changes the process-wide time.Local, so no test in this
// package may call t.Parallel.
func utc(t *testing.T) {
	local := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = local })
}

func TestMarkdownSections(t *testing.T) {
	utc(t)
	md := sample().Markdown()
	for _, want := range []string{
		"- **Status:** open",
		"- **Due:** 2026-10-01",
		"- **Project:** Web / Doing",
		"## Fields",
		"- **CPA:** CPA-2491",
		"Use **SSO**.",
		"- [x] Write test",
		"1. [shot.png](https://app.asana.com/a/1)",
		"## Activity",
		"### Sam · 2026-09-20 10:00",
		"Looks good",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Branch Name") {
		t.Error("empty custom fields must be omitted")
	}
}

func TestMarkdownInterleavesActivity(t *testing.T) {
	utc(t)
	tk := sample()
	tk.Events = []asana.Story{
		{CreatedAt: "2026-09-19T09:00:00Z", CreatedBy: &asana.Ref{Name: "Amy"}, Text: "assigned to Sam"},
		{CreatedAt: "2026-09-21T09:00:00Z", Text: "changed the due date\nto Oct 3"},
	}
	md := tk.Markdown()
	first, comment, last := strings.Index(md, "- Amy · 2026-09-19 09:00 · assigned to Sam"), strings.Index(md, "### Sam · 2026-09-20 10:00"), strings.Index(md, "- Unknown · 2026-09-21 09:00 · changed the due date to Oct 3")
	if first < 0 || comment < first || last < comment {
		t.Fatalf("activity out of order:\n%s", md)
	}
}

func TestCommentFilesSkipInlineImages(t *testing.T) {
	utc(t)
	tk := sample()
	tk.Comments[0].HTMLText = `<body>See <img data-asana-gid="1" src="x"/></body>`
	tk.Comments[0].Attachments = []asana.Ref{{GID: "1", Name: "shot.png"}, {GID: "2", Name: "notes.pdf"}, {GID: "3", Name: "log.txt"}}
	if files := Files(tk.Comments[0]); len(files) != 2 || files[0].GID != "2" || files[1].GID != "3" {
		t.Fatalf("Files = %+v", files)
	}
	if md := tk.Markdown(); !strings.Contains(md, "\n\nAttached: notes.pdf, log.txt") {
		t.Fatalf("markdown missing the comment's files:\n%s", md)
	}
	if md := sample().Markdown(); strings.Contains(md, "Attached:") {
		t.Fatalf("comment without files lists some:\n%s", md)
	}
}

func TestMarkdownStripsControlCharacters(t *testing.T) {
	md := sample().Markdown()
	if strings.ContainsAny(md, "\x1b\u009b") {
		t.Fatalf("control characters leaked: %q", md)
	}
	if !strings.HasPrefix(md, "# Fix login\n") {
		t.Fatalf("title line = %q", strings.SplitN(md, "\n", 2)[0])
	}
}

func TestCommentMarkdown(t *testing.T) {
	for _, tt := range []struct {
		name  string
		story asana.Story
		want  string
	}{
		{"plain", asana.Story{Text: "Plain text"}, "Plain text"},
		{"formatting", asana.Story{HTMLText: `<body><strong>Bold</strong> <a href="https://example.com">link</a></body>`}, "**Bold** [link](https://example.com)"},
		{"mention", asana.Story{HTMLText: `<body><a data-asana-gid="123" data-asana-type="user" href="https://app.asana.com/0/123/list">Amy</a></body>`}, "[Amy](asana:123)"},
		{"image", asana.Story{HTMLText: `<body><img data-asana-gid="456" src="https://expired.test/image"/></body>`}, "![](asana:456)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := CommentMarkdown(tt.story); got != tt.want {
				t.Fatalf("Markdown = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHTMLToMarkdownAutolinksURLText(t *testing.T) {
	for in, want := range map[string]string{
		`<a href="https://google.com">https://google.com</a>`: "<https://google.com>",
		`<a href="https://g.com/a_b">https://g.com/a_b</a>`:   "<https://g.com/a_b>",
		`<a href="https://google.com">Google</a>`:             "[Google](https://google.com)",
		`<a href="/docs">/docs</a>`:                           "[/docs](/docs)",
	} {
		if got := HTMLToMarkdown("<body>" + in + "</body>"); got != want {
			t.Errorf("HTMLToMarkdown(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestHTMLToMarkdownUserMentions(t *testing.T) {
	for _, tt := range []struct {
		name, html, want string
	}{
		{"user mention", `<a data-asana-type="user" data-asana-gid="123" href="https://app.asana.com/0/123/list">@Austin Fishbaugh</a>`, "@Austin Fishbaugh"},
		{"formatted name", `<a data-asana-type="user" href="https://app.asana.com/0/123/list"><strong>@Austin &amp; Sam</strong></a>`, "**@Austin & Sam**"},
		{"ordinary profile link", `<a href="https://app.asana.com/0/123/list">@Austin Fishbaugh</a>`, "[@Austin Fishbaugh](https://app.asana.com/0/123/list)"},
		{"task mention", `<a data-asana-type="task" data-asana-gid="123" href="https://app.asana.com/0/0/123">Task</a>`, "[Task](https://app.asana.com/0/0/123)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTMLToMarkdown("<body>" + tt.html + "</body>"); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}

	// Both reader views share the converter, including the inline-image path.
	body := `<body>Hello <a data-asana-type="user" href="https://app.asana.com/0/123/list">@Austin Fishbaugh</a>, see <a href="https://example.com">docs</a>.</body>`
	want := "Hello @Austin Fishbaugh, see [docs](https://example.com)."
	tk := sample()
	tk.Comments[0].HTMLText = body
	if md := tk.Markdown(); !strings.Contains(md, want) || strings.Contains(md, "https://app.asana.com/0/123/list") {
		t.Fatalf("comment Markdown = %q", md)
	}
	if parts := SplitImages(body); len(parts) != 1 || parts[0].Markdown != want {
		t.Fatalf("comment parts = %+v", parts)
	}
}

func TestHTMLToMarkdownCodeBlocks(t *testing.T) {
	for _, tt := range []struct {
		name, html, want string
	}{
		{"standalone after prose", "Before\n\n<code>[fees] ; early = [&quot;ED&quot;]</code>", "Before\n\n```\n[fees] ; early = [\"ED\"]\n```"},
		{"standalone before prose", "<code>x</code>\n\nAfter", "```\nx\n```\n\nAfter"},
		{"multiline", "<code>one\n  two\n\nthree</code>", "```\none\n  two\n\nthree\n```"},
		{"paragraph", "<p><code>x</code></p>", "```\nx\n```"},
		{"line breaks", "Before<br><code>x</code><br>After", "Before\n\n```\nx\n```\n\nAfter"},
		{"nested pre", "<pre><code>one\n  two</code></pre>", "```\none\n  two\n```"},
		{"embedded fence", "<code>```\nx\n```</code>", "````\n```\nx\n```\n````"},
		{"inline", "Use <code>x</code> now.", "Use `x` now."},
		{"inline at start", "<code>x</code> now.", "`x` now."},
		{"inline at end", "Use <code>x</code>", "Use `x`"},
		{"formatted inline", "Use <strong><code>x</code></strong> now.", "Use **`x`** now."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTMLToMarkdown("<body>" + tt.html + "</body>"); got != tt.want {
				t.Fatalf("HTMLToMarkdown(%q) = %q, want %q", tt.html, got, tt.want)
			}
		})
	}
}

func TestHTMLToMarkdownKeepsNewlines(t *testing.T) {
	html := "<body><strong>Q?</strong>\nAnswer.\n\nNext.\n\n<ul><li>a</li><li>b</li></ul>\nAfter.</body>"
	want := "**Q?**  \nAnswer.\n\nNext.\n\n- a\n- b\n\nAfter."
	if got := HTMLToMarkdown(html); got != want {
		t.Fatalf("HTMLToMarkdown = %q, want %q", got, want)
	}
}

func TestJSONFlattensTaskAndIncludesExtras(t *testing.T) {
	b, err := json.Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"gid":"1"`, `"comments":[`, `"attachments":[`, `"subtasks":[`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("json missing %s: %s", want, b)
		}
	}
}

func TestFetchCombinesEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tasks/1":
			io.WriteString(w, `{"data":{"gid":"1","name":"T","num_subtasks":1}}`)
		case "/tasks/1/stories":
			io.WriteString(w, `{"data":[{"gid":"e","type":"system","text":"assigned to you"},{"gid":"s","type":"comment","html_text":"<body>c</body>"}]}`)
		case "/attachments":
			io.WriteString(w, `{"data":[{"gid":"a","name":"f.pdf"}]}`)
		case "/tasks/1/subtasks":
			io.WriteString(w, `{"data":[{"gid":"2","name":"sub"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := asana.New("tok")
	c.BaseURL = srv.URL
	tk, err := Fetch(context.Background(), c, "1")
	if err != nil {
		t.Fatal(err)
	}
	if tk.Name != "T" || len(tk.Comments) != 1 || tk.Comments[0].GID != "s" || len(tk.Events) != 1 || tk.Events[0].GID != "e" ||
		len(tk.Attachments) != 1 || len(tk.Subtasks) != 1 {
		t.Fatalf("ticket = %+v", tk)
	}
}

func TestFetchSkipsSubtasksWhenTaskHasNone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tasks/1":
			io.WriteString(w, `{"data":{"gid":"1","name":"T","num_subtasks":0}}`)
		case "/tasks/1/stories", "/attachments":
			io.WriteString(w, `{"data":[]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := asana.New("tok")
	c.BaseURL = srv.URL
	if tk, err := Fetch(context.Background(), c, "1"); err != nil || tk.Name != "T" || tk.Subtasks != nil {
		t.Fatalf("ticket = %+v, err = %v", tk, err)
	}
}

func TestListPicksViewEndpoint(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/users/me/user_task_list" {
			io.WriteString(w, `{"data":{"gid":"55"}}`)
			return
		}
		if r.URL.Query().Get("completed_since") == "" {
			t.Error("missing completed_since")
		}
		io.WriteString(w, `{"data":[{"gid":"1","name":"T"}]}`)
	}))
	defer srv.Close()
	c := asana.New("tok")
	c.BaseURL = srv.URL
	if tasks, err := List(context.Background(), c, "w", ""); err != nil || len(tasks) != 1 {
		t.Fatalf("my tasks: %v %v", tasks, err)
	}
	if _, err := List(context.Background(), c, "w", "9"); err != nil {
		t.Fatal(err)
	}
	want := "/users/me/user_task_list,/user_task_lists/55/tasks,/projects/9/tasks"
	if got := strings.Join(paths, ","); got != want {
		t.Fatalf("paths = %s, want %s", got, want)
	}
}

func TestSplitImages(t *testing.T) {
	html := `<body>Before<img data-asana-gid="111" src="https://a/1.png" alt="one.png">` +
		`<ul><li><img data-asana-gid="222" src="https://a/2.png"></li></ul><img src="https://a/3.png"></body>`
	parts := SplitImages(html)
	want := []RichPart{
		{Markdown: "Before"},
		{Markdown: "![one.png](https://a/1.png)", ImageGID: "111"},
		{Markdown: "![](https://a/2.png)", ImageGID: "222"},
		{Markdown: "![](https://a/3.png)"},
	}
	if !slices.Equal(parts, want) {
		t.Fatalf("parts = %#v", parts)
	}
	if gids := ImageGIDs(html); !slices.Equal(gids, []string{"111", "222"}) {
		t.Fatalf("gids = %v", gids)
	}
}

func TestLinks(t *testing.T) {
	tk := Ticket{
		Task: asana.Task{HTMLNotes: `<body>See <a href="https://a.test/spec">the
 spec</a>, <a href="https://b.test">https://b.test</a>, <a href="mailto:x@y.test">mail</a>,
 and <a href="https://app.asana.com/0/u" data-asana-type="user">@Sam</a>.</body>`},
		Comments: []asana.Story{
			{HTMLText: `<body><a href="https://a.test/spec">again</a> <a href="https://c.test/x?q=1">C</a></body>`},
		},
	}
	want := []Link{{"the spec", "https://a.test/spec"}, {"", "https://b.test"}, {"C", "https://c.test/x?q=1"}}
	if got := tk.Links(); !slices.Equal(got, want) {
		t.Fatalf("Links() = %+v, want %+v", got, want)
	}
}

func TestLinksBareURLs(t *testing.T) {
	tk := Ticket{
		Task: asana.Task{HTMLNotes: `<body>First https://first.test/a, then <a href="https://second.test">https://label.test</a>, ` +
			`and (https://en.wikipedia.org/wiki/Foo_(bar)). Skip <code>https://code.test</code>, ` +
			`<pre>https://pre.test</pre>, and wordhttps://glued.test.</body>`},
		Comments: []asana.Story{
			{HTMLText: `<body><a data-asana-type="user" href="https://app.asana.com/0/1/">@Victoria</a> check ` +
				`https://first.test/a and https://app.asana.com/1/65277123677205/project/1205072168838609/task/1221035426670852</body>`},
			{Text: "Plain fallback: 'http://plain.test/x?a=1&b=2'!"},
		},
	}
	want := []Link{
		{"", "https://first.test/a"},
		{"https://label.test", "https://second.test"},
		{"", "https://en.wikipedia.org/wiki/Foo_(bar)"},
		{"", "https://app.asana.com/1/65277123677205/project/1205072168838609/task/1221035426670852"},
		{"", "http://plain.test/x?a=1&b=2"},
	}
	if got := tk.Links(); !slices.Equal(got, want) {
		t.Fatalf("Links() = %+v, want %+v", got, want)
	}
}
