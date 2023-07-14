package api

import (
	"context"
	"fmt"
	"freefrom.space/nobot/mtt"
	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/rs/zerolog/log"
	"sort"
)

func (h *AppHandler) MirrorTwitter(ctx context.Context) error {
	log.Info().Msg("hello mirror twitter")
	ttUserList := []string{
		//"womenshumor",
		"xkcdComic",
	}
	rssUrlFormat := "http://localhost:8055/%s/rss"

	fp := AppFeedParser()
	mdConverter := md.NewConverter("", true, nil)

	fetchRssSource := func(url string) error {
		feed, err := fp.ParseURL(url)
		if err != nil {
			log.Err(err).Str("title", feed.Title).Str("url", url).Msg("fetch feed failed")
			return err
		}
		if len(feed.Items) == 0 {
			return nil
		}
		sort.Sort(feed)

		log.Info().
			Str("step", "3-1").
			Str("tag", "[fetch rss entries]").
			Str("url", url).
			Str("name", feed.Title).
			Str("feed root publish at", feed.Published).
			Int("feed item count", len(feed.Items)).
			Msg("feeds fetched ok")
		for _, feedItem := range feed.Items {
			var (
				descMd       = ""
				err    error = nil
			)
			if descMd, err = mdConverter.ConvertString(feedItem.Description); err != nil {
				continue
			}
			log.Info().
				Str("md desc", descMd).
				Str("txt desc", mtt.MarkdownToPlainText(descMd)).
				Str("guid", feedItem.GUID).
				Msg("twitter item")
		}
		return nil
	}
	for _, ttUser := range ttUserList {
		rssURL := fmt.Sprintf(rssUrlFormat, ttUser)
		_ = fetchRssSource(rssURL)
	}
	return nil
}
