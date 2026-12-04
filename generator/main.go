package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/flopp/dietenbach-parkrun-website/internal"
)

const maxImageDimension = 512
const latestEventCount = 5
const sheetsAPIURL = "https://sheets.googleapis.com"
const leafletAssetsBaseURL = "https://unpkg.com/leaflet@1.9.4"
const siteBaseURL = "https://parkrun.freiburg.run/"

var leafletAssets = []struct {
	sourcePath string
	outputPath string
}{
	{"dist/leaflet.css", "leaflet.css"},
	{"dist/leaflet.js", "leaflet.js"},
	{"dist/images/layers.png", "images/layers.png"},
	{"dist/images/layers-2x.png", "images/layers-2x.png"},
	{"dist/images/marker-icon.png", "images/marker-icon.png"},
	{"dist/images/marker-icon-2x.png", "images/marker-icon-2x.png"},
	{"dist/images/marker-shadow.png", "images/marker-shadow.png"},
	{"LICENSE", "LICENSE"},
}

var imageSource = regexp.MustCompile(`(src=["'])\.\./images/([^"']+)(["'])`)

type config struct {
	Google struct {
		APIKey  string `json:"api_key"`
		SheetID string `json:"sheet_id"`
	} `json:"google"`
	IndexNow struct {
		Key string `json:"key"`
	} `json:"indexnow"`
	Wordpress struct {
		Site       string `json:"site"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		TargetPost string `json:"target_post"`
	} `json:"wordpress"`
}

type sheetData struct {
	Headers []string
	Rows    [][]string
	AllRows [][]string
}

type event struct {
	Index        string
	Date         string
	Temperature  string
	Special      string
	Cafe         string
	Runners      string
	ResultsURL   string
	ReportURL    string
	ReportAuthor string
	PhotosURL    string
	Future       bool
}

func (e *event) IndexDate() string {
	return fmt.Sprintf("%s #%s", e.Date, e.Index)
}

func getTemperatureForEvent(eventDate time.Time) (float64, error) {
	return internal.GetTemperatureForEvent(eventDate)
}

type pageData struct {
	Updated      string
	Events       []event
	LatestEvents []event
}

func main() {
	sourceDir := flag.String("source", "./www", "directory containing the site template and static assets")
	imageDir := flag.String("images", "./images", "directory containing source images")
	outputDir := flag.String("output", "./output", "directory to write the generated site")
	configPath := flag.String("config", "./secrets.json", "path to Google Sheets configuration")
	cacheDir := flag.String("cache", ".cache", "base directory for cached data")
	wordpress := flag.Bool("wordpress", false, "enable WordPress integration")

	flag.Parse()

	internal.SetCacheDir(*cacheDir)

	settings, err := readConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read configuration:", err)
		os.Exit(1)
	}

	today := time.Now()

	if err := generate(*sourceDir, *imageDir, *outputDir, settings, today); err != nil {
		fmt.Fprintln(os.Stderr, "site generation failed:", err)
		os.Exit(1)
	}

	if *wordpress {
		if err := publishToWordpress(*outputDir, settings); err != nil {
			fmt.Fprintln(os.Stderr, "WordPress publishing failed:", err)
			os.Exit(1)
		}
	}
}

func generate(sourceDir, imageDir, outputDir string, settings config, today time.Time) error {
	client := &http.Client{Timeout: 30 * time.Second}
	return generateWithDependencies(sourceDir, imageDir, outputDir, settings, client, sheetsAPIURL, leafletAssetsBaseURL, today)
}

func generateWithDependencies(sourceDir, imageDir, outputDir string, settings config, client *http.Client, apiURL, leafletBaseURL string, today time.Time) error {
	events, err := fetchEvents(context.Background(), client, apiURL, settings)
	if err != nil {
		return err
	}

	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("clear output directory: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	var sitemapPages []string
	writePage := func(name, html string) error {
		if err := os.WriteFile(filepath.Join(outputDir, name), []byte(html), 0o644); err != nil {
			return fmt.Errorf("write generated HTML %q: %w", name, err)
		}
		sitemapPages = append(sitemapPages, name)
		return nil
	}

	stylesheetPath, err := copyFingerprintAsset(sourceDir, outputDir, "style.css")
	if err != nil {
		return fmt.Errorf("copy stylesheet: %w", err)
	}
	frameworkPath, err := copyFingerprintAsset(sourceDir, outputDir, "blades.min.css")
	if err != nil {
		return fmt.Errorf("copy Blades CSS: %w", err)
	}
	scriptPath, err := copyFingerprintAsset(sourceDir, outputDir, "main.js")
	if err != nil {
		return fmt.Errorf("copy JavaScript: %w", err)
	}

	templatePath := filepath.Join(sourceDir, "index.html")
	templateContent, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("read HTML template %q: %w", templatePath, err)
	}

	displayEvents, latestEvents, err := prepareEvents(events, today)
	if err != nil {
		return err
	}
	data := pageData{Updated: today.Format("15:04 02.01.2006"), Events: displayEvents, LatestEvents: latestEvents}
	rendered, err := renderTemplate(string(templateContent), data)
	if err != nil {
		return fmt.Errorf("render HTML template: %w", err)
	}
	html, err := processImages(rendered, imageDir, filepath.Join(outputDir, "img"))
	if err != nil {
		return err
	}
	html = fingerprintAssetReferences(html, frameworkPath, stylesheetPath, scriptPath)
	if err := writePage("index.html", html); err != nil {
		return err
	}

	eventsTemplatePath := filepath.Join(sourceDir, "events.html")
	eventsTemplate, err := os.ReadFile(eventsTemplatePath)
	if err != nil {
		return fmt.Errorf("read events page template %q: %w", eventsTemplatePath, err)
	}
	rendered, err = renderTemplate(string(eventsTemplate), data)
	if err != nil {
		return fmt.Errorf("render events page template: %w", err)
	}
	rendered = fingerprintAssetReferences(rendered, frameworkPath, stylesheetPath, scriptPath)
	if err := writePage("events.html", rendered); err != nil {
		return err
	}

	wordPressEventsTemplatePath := filepath.Join(sourceDir, "events-wordpress.html")
	wordPressEventsTemplate, err := os.ReadFile(wordPressEventsTemplatePath)
	if err != nil {
		return fmt.Errorf("read WordPress events page template %q: %w", wordPressEventsTemplatePath, err)
	}
	rendered, err = renderTemplate(string(wordPressEventsTemplate), data)
	if err != nil {
		return fmt.Errorf("render WordPress events page template: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "events-wordpress.html"), []byte(rendered), 0o644); err != nil {
		return fmt.Errorf("write generated WordPress events page: %w", err)
	}

	for _, name := range []string{"course.geojson", "counter.php", ".htaccess", "robots.txt", "blades.LICENSE.md", "pico.LICENSE.md"} {
		if err := copyFile(filepath.Join(sourceDir, name), filepath.Join(outputDir, name)); err != nil {
			return fmt.Errorf("copy site asset %q: %w", name, err)
		}
	}
	if err := downloadLeafletAssets(client, leafletBaseURL, filepath.Join(outputDir, "leaflet")); err != nil {
		return err
	}

	if err := writeSitemap(outputDir, sitemapPages, today); err != nil {
		return err
	}

	if err := writeIndexNow(outputDir, settings.IndexNow.Key); err != nil {
		return fmt.Errorf("write IndexNow: %w", err)
	}

	fmt.Printf("Generated site in %s\n", outputDir)
	return nil
}

func writeSitemap(outputDir string, pages []string, today time.Time) error {
	type sitemapURL struct {
		Location string `xml:"loc"`
		LastMod  string `xml:"lastmod"`
	}
	sitemap := struct {
		XMLName xml.Name     `xml:"urlset"`
		XMLNS   string       `xml:"xmlns,attr"`
		URLs    []sitemapURL `xml:"url"`
	}{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, page := range pages {
		location := siteBaseURL
		if page != "index.html" {
			location += (&url.URL{Path: page}).EscapedPath()
		}
		sitemap.URLs = append(sitemap.URLs, sitemapURL{Location: location, LastMod: today.Format("2006-01-02")})
	}
	content, err := xml.MarshalIndent(sitemap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode sitemap: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "sitemap.xml"), append([]byte(xml.Header), append(content, '\n')...), 0o644); err != nil {
		return fmt.Errorf("write sitemap: %w", err)
	}
	return nil
}

func writeIndexNow(outputDir string, key string) error {
	// write <key> to <key>.txt in the output directory
	if err := os.WriteFile(filepath.Join(outputDir, key+".txt"), []byte(key), 0o644); err != nil {
		return fmt.Errorf("write IndexNow key file: %w", err)
	}
	return nil
}

func copyFingerprintAsset(sourceDir, outputDir, name string) (string, error) {
	content, err := os.ReadFile(filepath.Join(sourceDir, name))
	if err != nil {
		return "", err
	}

	checksum := sha256.Sum256(content)
	extension := filepath.Ext(name)
	fingerprintedName := strings.TrimSuffix(name, extension) + "." + hex.EncodeToString(checksum[:]) + extension
	if err := os.WriteFile(filepath.Join(outputDir, fingerprintedName), content, 0o644); err != nil {
		return "", err
	}
	return fingerprintedName, nil
}

func fingerprintAssetReferences(html, frameworkPath, stylesheetPath, scriptPath string) string {
	html = strings.ReplaceAll(html, `href="blades.min.css"`, `href="`+frameworkPath+`"`)
	html = strings.ReplaceAll(html, `href="style.css"`, `href="`+stylesheetPath+`"`)
	html = strings.ReplaceAll(html, `src="main.js"`, `src="`+scriptPath+`"`)
	return html
}

func downloadLeafletAssets(client *http.Client, baseURL, outputDir string) error {
	for _, asset := range leafletAssets {
		requestURL := strings.TrimRight(baseURL, "/") + "/" + asset.sourcePath
		response, err := client.Get(requestURL)
		if err != nil {
			return fmt.Errorf("download Leaflet asset %q: %w", asset.sourcePath, err)
		}
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			response.Body.Close()
			return fmt.Errorf("download Leaflet asset %q: server returned HTTP %s", asset.sourcePath, response.Status)
		}

		destination := filepath.Join(outputDir, filepath.FromSlash(asset.outputPath))
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			response.Body.Close()
			return fmt.Errorf("create directory for Leaflet asset %q: %w", asset.outputPath, err)
		}
		if err := writeFile(destination, response.Body); err != nil {
			response.Body.Close()
			return fmt.Errorf("save Leaflet asset %q: %w", asset.outputPath, err)
		}
		if err := response.Body.Close(); err != nil {
			return fmt.Errorf("finish downloading Leaflet asset %q: %w", asset.outputPath, err)
		}
	}
	return nil
}

func readConfig(path string) (config, error) {
	file, err := os.Open(path)
	if err != nil {
		return config{}, fmt.Errorf("open Google Sheets config %q: %w", path, err)
	}
	defer file.Close()

	var settings config
	if err := json.NewDecoder(file).Decode(&settings); err != nil {
		return config{}, fmt.Errorf("decode Google Sheets config %q: %w", path, err)
	}
	if strings.TrimSpace(settings.Google.APIKey) == "" {
		return config{}, fmt.Errorf("Google Sheets config %q is missing google.api_key", path)
	}
	if strings.TrimSpace(settings.Google.SheetID) == "" {
		return config{}, fmt.Errorf("Google Sheets config %q is missing google.sheet_id", path)
	}
	return settings, nil
}

func fetchEvents(ctx context.Context, client *http.Client, apiURL string, settings config) (sheetData, error) {
	endpoint, err := url.Parse(strings.TrimRight(apiURL, "/"))
	if err != nil {
		return sheetData{}, fmt.Errorf("parse Google Sheets API URL: %w", err)
	}
	endpoint.Path += "/v4/spreadsheets/" + settings.Google.SheetID + "/values/'Parkrun'!A:ZZ"

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return sheetData{}, fmt.Errorf("create Google Sheets request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Goog-Api-Key", settings.Google.APIKey)
	response, err := client.Do(request)
	if err != nil {
		return sheetData{}, fmt.Errorf("fetch Parkrun sheet: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return sheetData{}, fmt.Errorf("Google Sheets API returned HTTP %s", response.Status)
	}

	var result struct {
		Values [][]any `json:"values"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 10<<20))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return sheetData{}, fmt.Errorf("decode Parkrun sheet response: %w", err)
	}
	events, err := parseSheetValues(result.Values, time.Now())
	if err != nil {
		return sheetData{}, fmt.Errorf("parse Parkrun sheet rows: %w", err)
	}
	return events, nil
}

func parseSheetValues(values [][]any, today time.Time) (sheetData, error) {
	if len(values) == 0 {
		return sheetData{}, nil
	}

	columnCount := 0
	for _, row := range values {
		columnCount = max(columnCount, len(row))
	}
	headers := make([]string, columnCount)
	for column := range headers {
		if column < len(values[0]) {
			headers[column] = strings.TrimSpace(sheetCell(values[0][column]))
		}
		if headers[column] == "" {
			headers[column] = fmt.Sprintf("Spalte %d", column+1)
		}
	}

	indexColumn := findColumn(headers, "index")
	dateColumn := findColumn(headers, "date", "event date", "datum", "veranstaltungsdatum")
	if indexColumn < 0 {
		return sheetData{}, fmt.Errorf("missing INDEX column")
	}
	if dateColumn < 0 {
		return sheetData{}, fmt.Errorf("missing date column")
	}

	eventRows := make([][]string, 0, len(values)-1)
	for _, sourceRow := range values[1:] {
		row := make([]string, columnCount)
		for column, value := range sourceRow {
			row[column] = sheetCell(value)
		}

		eventRows = append(eventRows, row)
	}

	return sheetData{Headers: headers, Rows: eventRows}, nil
}

func prepareEvents(data sheetData, today time.Time) ([]event, []event, error) {
	columns := map[string]int{}
	for _, name := range []string{"INDEX", "DATE", "SPECIAL", "RUNNERS", "RESULTS", "REPORT", "AUTHOR", "PHOTOS"} {
		index := findColumn(data.Headers, name)
		if index < 0 {
			return nil, nil, fmt.Errorf("missing %s column in Parkrun sheet", name)
		}
		columns[name] = index
	}
	cafeColumn := findColumn(data.Headers, "CAFE")
	temperatureColumn := findColumn(data.Headers, "TEMP")

	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	events := make([]event, 0, len(data.Rows))
	latest := make([]event, 0, latestEventCount)
	for _, row := range data.Rows {
		cell := func(name string) string {
			return strings.TrimSpace(row[columns[name]])
		}
		cafe := ""
		if cafeColumn >= 0 {
			cafe = strings.TrimSpace(row[cafeColumn])
		}

		index := cell("INDEX")
		date := cell("DATE")
		temperature := ""
		if temperatureColumn >= 0 && temperatureColumn < len(row) {
			temperature = strings.TrimSpace(row[temperatureColumn])
		}
		special := cell("SPECIAL")
		runners := cell("RUNNERS")
		report := cell("REPORT")
		author := cell("AUTHOR")
		photos := cell("PHOTOS")

		future := false
		eventDate, err := parseEventDate(date, time.Local)
		if err == nil {
			if eventDate.After(todayStart) {
				future = true
			}
		}

		indexIsNumber := false
		if _, err := strconv.Atoi(index); err == nil {
			indexIsNumber = true
		}
		if temperature == "" && !future && indexIsNumber {
			// Get missing temperature for past parkrun event
			if temp, err := getTemperatureForEvent(eventDate); err == nil {
				fmt.Printf("Fetched temperature for event on %s: %.1f\n", date, temp)
				temperature = fmt.Sprintf("%.1f", temp)
			}
		}

		resultsURL := ""
		if runners != "" {
			resultsURL = "https://www.parkrun.com.de/dietenbach/results/" + index + "/"
		}

		if runners != "" && len(latest) < latestEventCount {
			latest = append(latest, event{
				Index:        index,
				Date:         date,
				Temperature:  temperature,
				Special:      special,
				Cafe:         cafe,
				Runners:      runners,
				ResultsURL:   resultsURL,
				ReportURL:    report,
				ReportAuthor: author,
				PhotosURL:    photos,
				Future:       future,
			})
		}
		events = append(events, event{
			Index:        index,
			Date:         date,
			Temperature:  temperature,
			Special:      special,
			Cafe:         cafe,
			Runners:      runners,
			ResultsURL:   resultsURL,
			ReportURL:    report,
			ReportAuthor: author,
			PhotosURL:    photos,
			Future:       future,
		})
	}
	return events, latest, nil
}

func eventResultsURL(index, date string, today time.Time) string {
	if _, err := strconv.Atoi(index); err != nil {
		return ""
	}

	if eventDate, err := parseEventDate(date, time.Local); err == nil {
		if eventDate.After(today) {
			return ""
		}
	}

	return "https://www.parkrun.com.de/dietenbach/results/" + index + "/"
}

func findColumn(headers []string, names ...string) int {
	for index, header := range headers {
		for _, name := range names {
			if strings.EqualFold(strings.TrimSpace(header), name) {
				return index
			}
		}
	}
	return -1
}

func parseEventDate(value string, location *time.Location) (time.Time, error) {
	for _, layout := range []string{
		"2006-01-02",
		"02.01.2006",
		"2.1.2006",
		"02/01/2006",
		"2/1/2006",
		"Jan 2, 2006",
		"January 2, 2006",
		time.RFC3339,
	} {
		date, err := time.ParseInLocation(layout, value, location)
		if err == nil {
			return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, location), nil
		}
	}
	return time.Time{}, fmt.Errorf("expected a supported date format")
}

func sheetCell(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func renderTemplate(source string, data pageData) (string, error) {
	parsed, err := template.New("index").Parse(source)
	if err != nil {
		return "", err
	}
	var output bytes.Buffer
	if err := parsed.Execute(&output, data); err != nil {
		return "", err
	}
	return output.String(), nil
}

func processImages(html, imageDir, outputImageDir string) (string, error) {
	matches := imageSource.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return html, nil
	}
	if err := os.MkdirAll(outputImageDir, 0o755); err != nil {
		return "", fmt.Errorf("create image directory: %w", err)
	}

	processed := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		name := filepath.Clean(filepath.FromSlash(match[2]))
		if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("invalid image path %q", match[2])
		}
		if _, done := processed[name]; done {
			continue
		}
		processed[name] = struct{}{}
		if err := processImage(filepath.Join(imageDir, name), filepath.Join(outputImageDir, name)); err != nil {
			return "", err
		}
	}

	return imageSource.ReplaceAllString(html, `${1}img/${2}${3}`), nil
}

func processImage(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open image %q: %w", source, err)
	}
	defer input.Close()

	decoded, err := jpeg.Decode(input)
	if err != nil {
		return fmt.Errorf("decode JPEG image %q: %w", source, err)
	}
	bounds := decoded.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= maxImageDimension && height <= maxImageDimension {
		if _, err := input.Seek(0, io.SeekStart); err != nil {
			return fmt.Errorf("rewind image %q: %w", source, err)
		}
		return writeFile(destination, input)
	}

	scale := float64(maxImageDimension) / float64(max(width, height))
	resizedWidth := max(1, int(float64(width)*scale))
	resizedHeight := max(1, int(float64(height)*scale))
	resized := resizeBilinear(decoded, resizedWidth, resizedHeight)

	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return fmt.Errorf("create image directory for %q: %w", destination, err)
	}
	output, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create resized image %q: %w", destination, err)
	}
	if err := jpeg.Encode(output, resized, &jpeg.Options{Quality: 82}); err != nil {
		output.Close()
		return fmt.Errorf("encode resized image %q: %w", destination, err)
	}
	if err := output.Close(); err != nil {
		return fmt.Errorf("finish resized image %q: %w", destination, err)
	}
	return nil
}

func resizeBilinear(source image.Image, width, height int) *image.RGBA {
	bounds := source.Bounds()
	result := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		sourceY := (float64(y)+0.5)*float64(bounds.Dy())/float64(height) - 0.5
		y0 := max(0, int(sourceY))
		y1 := min(bounds.Dy()-1, y0+1)
		yWeight := max(0, min(1, sourceY-float64(y0)))
		for x := 0; x < width; x++ {
			sourceX := (float64(x)+0.5)*float64(bounds.Dx())/float64(width) - 0.5
			x0 := max(0, int(sourceX))
			x1 := min(bounds.Dx()-1, x0+1)
			xWeight := max(0, min(1, sourceX-float64(x0)))

			topLeft := source.At(bounds.Min.X+x0, bounds.Min.Y+y0)
			topRight := source.At(bounds.Min.X+x1, bounds.Min.Y+y0)
			bottomLeft := source.At(bounds.Min.X+x0, bounds.Min.Y+y1)
			bottomRight := source.At(bounds.Min.X+x1, bounds.Min.Y+y1)
			result.SetRGBA(x, y, color.RGBA{
				R: interpolate(topLeft, topRight, bottomLeft, bottomRight, xWeight, yWeight, 0),
				G: interpolate(topLeft, topRight, bottomLeft, bottomRight, xWeight, yWeight, 1),
				B: interpolate(topLeft, topRight, bottomLeft, bottomRight, xWeight, yWeight, 2),
				A: 255,
			})
		}
	}
	return result
}

func interpolate(topLeft, topRight, bottomLeft, bottomRight color.Color, xWeight, yWeight float64, channel int) uint8 {
	component := func(value color.Color) float64 {
		r, g, b, _ := value.RGBA()
		switch channel {
		case 0:
			return float64(r) / 257
		case 1:
			return float64(g) / 257
		default:
			return float64(b) / 257
		}
	}
	top := component(topLeft)*(1-xWeight) + component(topRight)*xWeight
	bottom := component(bottomLeft)*(1-xWeight) + component(bottomRight)*xWeight
	return uint8(top*(1-yWeight) + bottom*yWeight + 0.5)
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	return writeFile(destination, input)
}

func writeFile(destination string, input io.Reader) error {
	output, err := os.Create(destination)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return err
	}
	if err := output.Close(); err != nil {
		return err
	}
	return nil
}

func publishToWordpress(outputDir string, settings config) error {
	// read html from outputDir/events-wordpress.html
	htmlPath := filepath.Join(outputDir, "events-wordpress.html")
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		return fmt.Errorf("failed to read HTML file: %w", err)
	}
	html := string(htmlBytes)

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", true),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), allocOpts...)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	ctx, cancelTimeout := context.WithTimeout(browserCtx, 20*time.Second)
	defer cancelTimeout()

	return publishToWordpressInBrowser(ctx, html, settings)
}

func publishToWordpressInBrowser(ctx context.Context, html string, settings config) error {
	loginURL := strings.TrimRight(settings.Wordpress.Site, "/")
	editURL := fmt.Sprintf("%s/post.php?post=%s&action=edit", loginURL, settings.Wordpress.TargetPost)

	var currentContent string
	log.Printf("Browser step 1/4: Opening login page %s", loginURL)
	if err := chromedp.Do(ctx,
		chromedp.Navigate(loginURL),
		chromedp.WaitVisible(chromedp.ID("user_login")),
	); err != nil {
		return err
	}
	log.Println("Browser step 1/4 done: Login page is ready")

	log.Println("Browser step 2/4: Logging in")
	if err := chromedp.Do(ctx,
		chromedp.SendKeys(chromedp.ID("user_login"), settings.Wordpress.Username),
		chromedp.SendKeys(chromedp.ID("user_pass"), settings.Wordpress.Password),
		chromedp.Click(chromedp.ID("wp-submit")),
	); err != nil {
		return err
	}
	state, err := capturePageState(ctx)
	if err != nil {
		return fmt.Errorf("login submitted, but failed to inspect resulting page: %w", err)
	}
	log.Printf("Browser step 2/4 status: current_url=%s, title=%q, has_login_form=%t, has_admin_ui=%t", state.URL, state.Title, state.HasLoginForm, state.HasAdminUI)
	if state.Message != "" {
		log.Printf("Browser step 2/4 message: %s", state.Message)
	}
	if err := verifyLoginSucceeded(state); err != nil {
		return err
	}
	log.Println("Browser step 2/4 done: Login appears successful")

	log.Printf("Browser step 3/4: Opening editor page %s", editURL)
	if err := chromedp.Do(ctx,
		chromedp.Navigate(editURL),
		chromedp.WaitVisible(chromedp.ID("content-html")),
		chromedp.Click(chromedp.ID("content-html")),
		chromedp.WaitVisible(chromedp.ID("content")),
	); err != nil {
		return err
	}
	currentContent, err = chromedp.Run(ctx, chromedp.Value(chromedp.ID("content")))
	if err != nil {
		return err
	}
	log.Printf("Browser step 3/4 done: Editor loaded in text mode (current content size: %d bytes)", len(currentContent))

	log.Printf("Browser step 4/4: Replacing content with %d bytes and clicking Update", len(html))
	setContentScript := fmt.Sprintf(`(() => {
		const textarea = document.getElementById("content");
		if (!textarea) {
			throw new Error("textarea #content not found");
		}
		textarea.value = %q;
		textarea.dispatchEvent(new Event("input", { bubbles: true }));
		textarea.dispatchEvent(new Event("change", { bubbles: true }));
	})();`, html)
	if err := chromedp.Do(ctx, chromedp.EvaluateAsDevTools[chromedp.Void](setContentScript)); err != nil {
		return fmt.Errorf("replace editor content: %w", err)
	}
	if err := chromedp.Do(ctx,
		chromedp.Click(chromedp.ID("publish")),
		chromedp.WaitVisible(chromedp.ID("message")),
	); err != nil {
		return fmt.Errorf("submit WordPress update: %w", err)
	}
	log.Println("Browser step 4/4 done: Update submitted and confirmation message detected")
	return nil
}

type pageState struct {
	URL          string
	Title        string
	HasLoginForm bool
	HasAdminUI   bool
	Message      string
}

func capturePageState(ctx context.Context) (*pageState, error) {
	inspectCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	if err := chromedp.Do(inspectCtx, chromedp.Sleep(1500*time.Millisecond)); err != nil {
		return nil, err
	}
	state, err := chromedp.Run(inspectCtx, chromedp.Evaluate[pageState](`(() => {
			const node = document.querySelector('#login_error, .login .message, .notice, .error');
			return {
				URL: window.location.href,
				Title: document.title,
				HasLoginForm: Boolean(document.querySelector('#user_login')),
				HasAdminUI: Boolean(document.querySelector('#wpadminbar, #adminmenuwrap, body.wp-admin')),
				Message: node ? node.textContent.trim() : ""
			};
		})()`))
	if err != nil {
		return nil, err
	}

	return &state, nil
}

func verifyLoginSucceeded(state *pageState) error {
	if state.HasAdminUI {
		return nil
	}

	if state.HasLoginForm {
		msg := state.Message
		if msg == "" {
			msg = "no login error message was found"
		}
		return fmt.Errorf("login does not appear to have succeeded: still on login page (url=%s, title=%q, message=%q)", state.URL, state.Title, msg)
	}

	if strings.Contains(state.URL, "/wp-admin") && !strings.Contains(state.URL, "wp-login") {
		return nil
	}

	return fmt.Errorf("unable to confirm login success (url=%s, title=%q, message=%q)", state.URL, state.Title, state.Message)
}
