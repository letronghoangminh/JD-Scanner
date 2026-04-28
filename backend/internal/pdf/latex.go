package pdf

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"
)

//go:embed templates/*.tex.tmpl
var templatesFS embed.FS

// CV is the data passed to the LaTeX template.
type CV struct {
	Name           string         `json:"name"`
	Headline       string         `json:"headline"`
	Contact        Contact        `json:"contact"`
	Summary        string         `json:"summary"`
	Experience     []Experience   `json:"experience"`
	Education      []Education    `json:"education"`
	Certifications []Certification `json:"certifications"`
	Honors         []string       `json:"honors"`
	Skills         Skills         `json:"skills"`
	Additional     Additional     `json:"additional"`
}

type Contact struct {
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Location string `json:"location"`
	LinkedIn string `json:"linkedin"`
	GitHub   string `json:"github"`
	Blog     string `json:"blog"`
}

type Experience struct {
	Company  string   `json:"company"`
	Role     string   `json:"role"`
	Location string   `json:"location"`
	Dates    string   `json:"dates"`
	Bullets  []string `json:"bullets"`
	Tech     []string `json:"tech"`
}

type Education struct {
	School   string `json:"school"`
	Program  string `json:"program"`
	Location string `json:"location"`
	Dates    string `json:"dates"`
	Details  string `json:"details"`
}

type Certification struct {
	Name  string `json:"name"`
	Dates string `json:"dates"`
}

type Skills struct {
	Programming   []string `json:"programming"`
	Orchestration []string `json:"orchestration"`
	Observability []string `json:"observability"`
	Cicd          []string `json:"cicd"`
	Cloud         []string `json:"cloud"`
	Other         []string `json:"other"`
}

type Additional struct {
	Blog     string `json:"blog"`
	Linkedin string `json:"linkedin"`
	Github   string `json:"github"`
}

// texEscape escapes characters that have special meaning in LaTeX source.
func texEscape(s string) string {
	r := strings.NewReplacer(
		`\`, `\textbackslash{}`,
		`&`, `\&`,
		`%`, `\%`,
		`$`, `\$`,
		`#`, `\#`,
		`_`, `\_`,
		`{`, `\{`,
		`}`, `\}`,
		`~`, `\textasciitilde{}`,
		`^`, `\textasciicircum{}`,
	)
	return r.Replace(s)
}

var boldRe = regexp.MustCompile(`\*\*([^*\n]+?)\*\*`)

// texBold escapes LaTeX specials and converts markdown-style **bold** to \textbf{...}.
// Used for any free-form CV text where the LLM may emit emphasis around metrics or
// JD keywords (bullets, summary, education details, honors).
func texBold(s string) string {
	matches := boldRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return texEscape(s)
	}
	var out strings.Builder
	last := 0
	for _, m := range matches {
		outerStart, outerEnd := m[0], m[1]
		innerStart, innerEnd := m[2], m[3]
		out.WriteString(texEscape(s[last:outerStart]))
		out.WriteString(`\textbf{`)
		out.WriteString(texEscape(s[innerStart:innerEnd]))
		out.WriteString(`}`)
		last = outerEnd
	}
	out.WriteString(texEscape(s[last:]))
	return out.String()
}

func joinComma(items []string) string { return strings.Join(items, ", ") }

// stripProto turns "https://www.linkedin.com/in/x/" into "linkedin.com/in/x/"
// for display, preserving the raw href separately.
func stripProto(u string) string {
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimPrefix(u, "www.")
	return u
}

// joinContact renders the header contact line with exactly:
// phone · email · linkedin (raw url) · github (raw url).
// Location and blog go in the Additional Information section.
func joinContact(c Contact) string {
	var parts []string
	if c.Phone != "" {
		parts = append(parts, fmt.Sprintf(`\href{tel:%s}{%s}`, texEscape(c.Phone), texEscape(c.Phone)))
	}
	if c.Email != "" {
		parts = append(parts, fmt.Sprintf(`\href{mailto:%s}{%s}`, texEscape(c.Email), texEscape(c.Email)))
	}
	if c.LinkedIn != "" {
		parts = append(parts, fmt.Sprintf(`\href{%s}{%s}`, texEscape(c.LinkedIn), texEscape(stripProto(c.LinkedIn))))
	}
	if c.GitHub != "" {
		parts = append(parts, fmt.Sprintf(`\href{%s}{%s}`, texEscape(c.GitHub), texEscape(stripProto(c.GitHub))))
	}
	return strings.Join(parts, ` $|$ `)
}

func hasSkills(s Skills) bool {
	return len(s.Programming) > 0 || len(s.Orchestration) > 0 || len(s.Observability) > 0 ||
		len(s.Cicd) > 0 || len(s.Cloud) > 0 || len(s.Other) > 0
}

// pickBlog returns the candidate's blog URL from Contact (preferred) or Additional.
func pickBlog(c Contact, a Additional) string {
	if c.Blog != "" {
		return c.Blog
	}
	return a.Blog
}

func hasAdditional(c Contact, a Additional) bool {
	return c.Location != "" || pickBlog(c, a) != ""
}

var cvTemplate = template.Must(
	template.New("cv").Funcs(template.FuncMap{
		"tex":           texEscape,
		"texBold":       texBold,
		"joinComma":     joinComma,
		"joinContact":   joinContact,
		"stripProto":    stripProto,
		"pickBlog":      pickBlog,
		"hasSkills":     hasSkills,
		"hasAdditional": hasAdditional,
	}).ParseFS(templatesFS, "templates/cv_harvard.tex.tmpl"),
)

// RenderLatex returns the populated .tex source for the given CV data.
func RenderLatex(cv *CV) (string, error) {
	var b bytes.Buffer
	if err := cvTemplate.ExecuteTemplate(&b, "cv_harvard.tex.tmpl", cv); err != nil {
		return "", err
	}
	return b.String(), nil
}

// CompilePDF compiles a .tex source into a PDF byte slice using pdflatex.
// Runs twice to settle cross-references (typical LaTeX practice).
func CompilePDF(ctx context.Context, latex string) ([]byte, error) {
	dir, err := os.MkdirTemp("/tmp/latex", "cv-*")
	if err != nil {
		return nil, fmt.Errorf("mktemp: %w", err)
	}
	defer os.RemoveAll(dir)

	texPath := filepath.Join(dir, "cv.tex")
	if err := os.WriteFile(texPath, []byte(latex), 0o644); err != nil {
		return nil, err
	}

	for i := 0; i < 2; i++ {
		runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		cmd := exec.CommandContext(runCtx, "pdflatex",
			"-interaction=nonstopmode",
			"-halt-on-error",
			"-output-directory", dir,
			texPath,
		)
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		err := cmd.Run()
		cancel()
		if err != nil {
			return nil, fmt.Errorf("pdflatex: %w\n--- output ---\n%s", err, out.String())
		}
	}

	pdfPath := filepath.Join(dir, "cv.pdf")
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("read produced pdf: %w", err)
	}
	return data, nil
}

func init() {
	_ = os.MkdirAll("/tmp/latex", 0o755)
}
