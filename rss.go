package main

import (
    "context"
    "encoding/xml"
    "fmt"
    "html"
    "io"
    "net/http"
)

type RSSFeed struct {
    Channel struct {
        Title       string    `xml:"title"`
        Link        string    `xml:"link"`
        Description string    `xml:"description"`
        Item        []RSSItem `xml:"item"`
    } `xml:"channel"`
}

type RSSItem struct {
	Title 		string `xml:"title"`
	Link 		string `xml:"link"`
	Description string `xml:"description"`
	PubDate 	string `xml:"pubDate"`
}



func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		"GET",
		feedURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	request.Header.Set("User-Agent", "gator")

	client := &http.Client{}

	response, err := client.Do(request)
	if err != nil {
		return nil ,err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"unexpected status code: %d", response.StatusCode,
		)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}


	var feed RSSFeed

	err = xml.Unmarshal(data, &feed)
	if err != nil {
		return nil, err
	}

	feed.Channel.Title = html.UnescapeString(
		feed.Channel.Title,
	)

	feed.Channel.Description = html.UnescapeString(
		feed.Channel.Description,
	)

	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(
			feed.Channel.Item[i].Title,
		)
		
		feed.Channel.Item[i].Description = html.UnescapeString(
			feed.Channel.Item[i].Description,
		)
	}
	return &feed, nil
}