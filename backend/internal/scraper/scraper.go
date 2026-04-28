package scraper

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36"

// Fetch returns the readable text of a URL. It first tries a plain HTTP GET
// with browser-style headers; if that yields too little text it falls back
// to chromedp (headless Chromium).
func Fetch(ctx context.Context, url string) (string, error) {
	text, err := fetchHTTP(ctx, url)
	if err == nil {
		log.Printf("scraper: fetchHTTP %s -> %d chars", url, len(strings.TrimSpace(text)))
	} else {
		log.Printf("scraper: fetchHTTP %s -> error: %v", url, err)
	}
	if err == nil && len(strings.TrimSpace(text)) >= 500 {
		return text, nil
	}
	log.Printf("scraper: trying chromedp fallback for %s", url)
	htmlText, err2 := fetchChromedp(ctx, url)
	if err2 == nil {
		log.Printf("scraper: fetchChromedp -> %d chars", len(strings.TrimSpace(htmlText)))
	} else {
		log.Printf("scraper: fetchChromedp -> error: %v", err2)
	}
	if err2 == nil && len(strings.TrimSpace(htmlText)) >= 200 {
		return htmlText, nil
	}
	if err != nil && err2 != nil {
		return "", fmt.Errorf("fetch failed: http=%v, chromedp=%v", err, err2)
	}
	if text != "" {
		return text, nil
	}
	return htmlText, nil
}

func fetchHTTP(ctx context.Context, url string) (string, error) {
	c, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(c, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("http status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return "", err
	}
	return extractReadable(string(body))
}

func fetchChromedp(parent context.Context, url string) (string, error) {
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(parent,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.UserAgent(userAgent),
			chromedp.Flag("headless", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("disable-dev-shm-usage", true),
			chromedp.Flag("disable-extensions", true),
			chromedp.Flag("disable-background-networking", true),
			chromedp.Flag("disable-default-apps", true),
			chromedp.Flag("disable-sync", true),
			chromedp.Flag("disable-translate", true),
			chromedp.Flag("hide-scrollbars", true),
			chromedp.Flag("metrics-recording-only", true),
			chromedp.Flag("mute-audio", true),
			chromedp.Flag("no-first-run", true),
			chromedp.Flag("safebrowsing-disable-auto-update", true),
		)...,
	)
	defer cancelAlloc()

	timed, cancelTimed := context.WithTimeout(allocCtx, 45*time.Second)
	defer cancelTimed()
	taskCtx, cancelTask := chromedp.NewContext(timed)
	defer cancelTask()

	var html string
	if err := chromedp.Run(taskCtx,
		chromedp.Navigate(url),
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("html", &html),
	); err != nil {
		return "", err
	}
	return extractReadable(html)
}

// extractReadable strips HTML and returns the main visible text.
func extractReadable(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", err
	}
	doc.Find("script, style, nav, footer, header, noscript, svg, iframe, form").Remove()

	// Try the largest <main>/<article>/<section> first.
	candidates := []string{"main", "article", "[role=main]", "section.description__text", "div.show-more-less-html"}
	for _, sel := range candidates {
		if s := doc.Find(sel).First(); s.Length() > 0 {
			t := strings.TrimSpace(s.Text())
			if len(t) >= 400 {
				return cleanWhitespace(t), nil
			}
		}
	}
	return cleanWhitespace(strings.TrimSpace(doc.Find("body").Text())), nil
}

func cleanWhitespace(s string) string {
	out := make([]rune, 0, len(s))
	prevSpace := false
	for _, r := range s {
		if r == '\r' {
			continue
		}
		if r == '\n' {
			out = append(out, r)
			prevSpace = true
			continue
		}
		if r == ' ' || r == '\t' {
			if prevSpace {
				continue
			}
			prevSpace = true
			out = append(out, ' ')
			continue
		}
		prevSpace = false
		out = append(out, r)
	}
	// collapse 3+ newlines into 2
	str := string(out)
	for strings.Contains(str, "\n\n\n") {
		str = strings.ReplaceAll(str, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(str)
}

