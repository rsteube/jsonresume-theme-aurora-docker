package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"rsc.io/qr"
)

//go:embed templates
var templateFS embed.FS

//go:embed assets
var assetFS embed.FS

type Resume struct {
	Basics       Basics         `json:"basics"`
	Work         []Job          `json:"work"`
	Education    []Education    `json:"education"`
	Skills       []Skill        `json:"skills"`
	Certificates []Certificate  `json:"certificates"`
	Awards       []Award        `json:"awards"`
	Projects     []Project      `json:"projects"`
	Languages    []Language     `json:"languages"`
	Interests    []Interest     `json:"interests"`
	Meta         map[string]any `json:"meta"`
}

type Basics struct {
	Name     string    `json:"name"`
	Label    string    `json:"label"`
	Picture  string    `json:"picture"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
	Website  string    `json:"website"`
	Summary  string    `json:"summary"`
	Location *Location `json:"location"`
	Profiles []Profile `json:"profiles"`
}

type Location struct {
	Address     string `json:"address"`
	PostalCode  string `json:"postalCode"`
	City        string `json:"city"`
	CountryCode string `json:"countryCode"`
	Region      string `json:"region"`
}

type Profile struct {
	Network  string `json:"network"`
	URL      string `json:"url"`
	Username string `json:"username"`
}

type Job struct {
	Company    string   `json:"company"`
	Position   string   `json:"position"`
	Website    string   `json:"website"`
	StartDate  string   `json:"startDate"`
	EndDate    string   `json:"endDate"`
	Summary    string   `json:"summary"`
	Highlights []string `json:"highlights"`
}

type Education struct {
	Institution string `json:"institution"`
	Area        string `json:"area"`
	StudyType   string `json:"studyType"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
	GPA         string `json:"gpa"`
}

type Skill struct {
	Name     string `json:"name"`
	Level    string `json:"level"`
	Category string `json:"category"`
	Icon     string `json:"icon"`
}

type Certificate struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Date   string `json:"date"`
	Issuer string `json:"issuer"`
}

type Award struct {
	Title   string `json:"title"`
	Date    string `json:"date"`
	Awarder string `json:"awarder"`
	Summary string `json:"summary"`
}

type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Roles       []string `json:"roles"`
	Website     string   `json:"website"`
	Keywords    []string `json:"keywords"`
}

type Language struct {
	Language string `json:"language"`
	Fluency  string `json:"fluency"`
}

type Interest struct {
	Name string   `json:"name"`
	Tags []string `json:"keywords"`
}

type SkillGroup struct {
	Category string
	Skills   []Skill
}

type View struct {
	Resume
	Categories      []SkillGroup
	TotalExperience string
	FileName        string
	ThemeClass      string
}

var funcs = template.FuncMap{
	"date": func(value, layout string) string {
		if value == "" {
			return ""
		}
		t, err := time.Parse("2006-01-02", value)
		if err != nil {
			return value
		}
		return t.Format(layout)
	},
}

var spacePattern = regexp.MustCompile(`[^a-z0-9]+`)

func kebab(s string) string {
	return strings.Trim(spacePattern.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func parseResume(path string) (*Resume, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	resume := &Resume{}
	if err := json.Unmarshal(data, resume); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return resume, nil
}

func newView(resume *Resume) *View {
	groups := map[string][]Skill{}
	order := []string{}
	for _, skill := range resume.Skills {
		if skill.Category == "" {
			continue
		}
		if _, ok := groups[skill.Category]; !ok {
			order = append(order, skill.Category)
		}
		groups[skill.Category] = append(groups[skill.Category], skill)
	}
	categories := []SkillGroup{}
	for _, category := range order {
		categories = append(categories, SkillGroup{Category: category, Skills: groups[category]})
	}
	earliest := time.Time{}
	for _, job := range resume.Work {
		if start, err := time.Parse("2006-01-02", job.StartDate); err == nil && (earliest.IsZero() || start.Before(earliest)) {
			earliest = start
		}
	}
	total := ""
	if !earliest.IsZero() {
		months := int(time.Since(earliest).Hours() / 24 / 30.44)
		total = fmt.Sprintf("%d years %d months", months/12, months%12)
	}
	return &View{
		Resume:          *resume,
		Categories:      categories,
		TotalExperience: total,
		FileName:        kebab(resume.Basics.Name) + "-resume-" + time.Now().Format("2006-01-02"),
		ThemeClass:      "theme-" + env("THEME_NO", "0"),
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func resumePath() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "resume.json"
}

func main() {
	tmpl := template.Must(template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html"))

	sub, err := fs.Sub(assetFS, "assets")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		resume, err := parseResume(resumePath())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := tmpl.ExecuteTemplate(w, "resume", newView(resume)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("GET /qrcode.svg", func(w http.ResponseWriter, r *http.Request) {
		resume, err := parseResume(resumePath())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		svg, err := qrSVG(vcard(&resume.Basics))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(svg))
	})

	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))

	addr := env("ADDR", ":8080")
	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func vcard(b *Basics) string {
	var v strings.Builder
	v.WriteString("BEGIN:VCARD\nVERSION:4.0\n")
	name := strings.Fields(b.Name)
	first := strings.Join(name[:len(name)-1], " ")
	last := name[len(name)-1]
	fmt.Fprintf(&v, "N:%s;%s\nFN:%s\n", last, first, b.Name)
	fmt.Fprintf(&v, "URL:%s\nROLE:%s\n", b.Website, b.Label)
	if b.Location != nil {
		l := b.Location
		fmt.Fprintf(&v, "ADR;TYPE=home;LABEL=\"%s\\n%s %s\\n%s\":;;%s;%s;;%s;%s\n",
			l.Address, l.PostalCode, l.City, l.CountryCode,
			l.Address, l.City, l.PostalCode, l.CountryCode)
	}
	fmt.Fprintf(&v, "EMAIL:%s\n", b.Email)
	if b.Phone != "" {
		fmt.Fprintf(&v, "TEL;TYPE=home,voice;VALUE=uri:tel:%s\n", b.Phone)
	}
	v.WriteString("END:VCARD")
	return v.String()
}

func qrSVG(content string) (string, error) {
	code, err := qr.Encode(content, qr.L)
	if err != nil {
		return "", err
	}
	bitmapSize := code.Size
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, bitmapSize, bitmapSize)
	svg.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	for y := 0; y < bitmapSize; y++ {
		for x := 0; x < bitmapSize; x++ {
			if code.Black(x, y) {
				fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="1" height="1"/>`, x, y)
			}
		}
	}
	svg.WriteString(`</svg>`)
	return svg.String(), nil
}
