// Команда smoke — проверка полного цикла: реальный список + fixture-статьи → pipeline.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"spider-go/internal/core"
	"spider-go/internal/core/steps"
	"spider-go/internal/httpclient"
	"spider-go/parsers/habr"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := httpclient.New(httpclient.Options{
		Timeout:    30 * time.Second,
		UserAgents: []string{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"},
	})
	p := habr.NewWithClient(client)

	// 1. Реальный список Хабра (если сайт доступен).
	var listItems []core.Item
	resp, err := client.Get(ctx, "https://habr.com/ru/articles/")
	if err != nil {
		fmt.Printf("live list unavailable: %v — using fixture\n", err)
	} else {
		listItems, err = p.Parse(ctx, core.Request{URL: "https://habr.com/ru/articles/"})
		if err != nil {
			log.Fatalf("Parse list: %v", err)
		}
		fmt.Printf("live list: %d article refs (html %d bytes)\n", len(listItems), len(resp.Body))
	}
	if len(listItems) == 0 {
		// Fallback: fixture.
		html, err := os.ReadFile("parsers/habr/testdata/list_page1.html")
		if err != nil {
			log.Fatal(err)
		}
		res, _ := p.ParseFromHTML(html, "https://habr.com/ru/articles/")
		listItems = res
		fmt.Printf("fixture list: %d article refs\n", len(listItems))
	}

	// 2. Статьи: из fixture (стабильно, без антибота).
	articleHTML, err := os.ReadFile("parsers/habr/testdata/article_1108804.html")
	if err != nil {
		log.Fatal(err)
	}
	articleItems, err := p.ParseFromHTML(articleHTML, "https://habr.com/ru/articles/1108804/")
	if err != nil {
		log.Fatalf("Parse article: %v", err)
	}
	for _, a := range articleItems {
		fmt.Printf("article %s: title=%q author=%q date=%v\n",
			a.ID, a.Fields["title"], a.Fields["author"], a.Fields["published_at"])
	}

	// 3. Pipeline: validate → normalize → dedupe (без store — нет БД в smoke).
	pipeline := core.NewPipeline(nil,
		steps.Validate(steps.ValidateOptions{}),
		steps.Normalize(steps.NormalizeOptions{}),
		steps.Dedupe(steps.DedupeOptions{}),
	)
	all := append(append([]core.Item{}, listItems...), articleItems...)
	res := pipeline.Process(ctx, all)
	fmt.Printf("pipeline: stored=%d errors=%d\n", res.Stored, len(res.Errors))
	if res.Stored != len(all) {
		log.Fatalf("pipeline lost items: %d/%d", res.Stored, len(all))
	}
	fmt.Println("SMOKE OK")
}
