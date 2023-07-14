package api

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"entgo.io/ent/dialect/sql"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/rssnote"
	"freefrom.space/nobot/core/rsssource"
	"freefrom.space/nobot/mtt"
	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/mmcdole/gofeed"
	"github.com/rs/zerolog/log"
)

var (
	once       sync.Once
	feedParser *gofeed.Parser
)

// AppFeedParser 获取日经中文网信息时,发现403错误,但浏览器可以打开,修改agent后可以正常获取
func AppFeedParser() *gofeed.Parser {
	once.Do(func() {
		feedParser = gofeed.NewParser()
		feedParser.UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.0.0 Safari/537.36 Edg/113.0.1774.57"
	})
	return feedParser
}

// FetchNotes fetch rss to db entry point
func (h *AppHandler) FetchNotes(ctx context.Context) error {

	log.Info().
		Str("step", "1").
		Str("tag", "[fetch rss entries]").
		Msg("begin fetching rss")

	// 从db中读取所有可用的source
	sourceList, err := h.Client.RssSource.Query().
		Where(rsssource.EnabledEQ(true),
			rsssource.WeightGTE(0)).
		Order(rsssource.ByWeight(sql.OrderDesc())).
		All(ctx)
	if err != nil {
		return err
	}

	log.Info().
		Str("step", "2").
		Str("tag", "[fetch rss entries]").
		Int("total enabled source count", len(sourceList)).
		Msg("begin fetching rss")
	fp := AppFeedParser()
	mdConverter := md.NewConverter("", true, nil)

	// 逐个处理所有源
	for idx, source := range sourceList {
		log.Info().
			Str("step", "3").
			Str("tag", "[fetch rss entries]").
			Int("processing", idx+1).
			Str("source name", source.Name).
			Str("source url", source.URL).
			Msg("going to fetch, compare and save")
		if err := FetchAndSaveRssNote(ctx, h.Client,
			source, fp, mdConverter); err != nil {
			log.Err(err).
				Str("name", source.Name).
				Str("url", source.URL).
				Msg("process rss source failed")
		}
	}

	return nil
}

func FetchAndSaveRssNote(ctx context.Context, client *core.Client,
	source *core.RssSource, fp *gofeed.Parser, mdConverter *md.Converter) error {
	// fetch current feed items
	fetchTime := time.Now()
	feed, err := fp.ParseURL(source.URL)
	if err != nil {
		log.Err(err).Str("name", source.Name).Str("url", source.URL).Msg("fetch feed failed")
		return err
	}
	CheckAndSaveFeedItems(ctx, client, fetchTime, source, mdConverter, feed)
	// order items by oldest to newest publish time
	return nil
}

// CheckAndSaveFeedItems save feed item to rss_notes table
// TODO compare oldest in feed items and news in db, and compare to remove duplicated
func CheckAndSaveFeedItems(ctx context.Context, client *core.Client,
	fetchedTime time.Time, source *core.RssSource, htmlToMarkdown *md.Converter, feed *gofeed.Feed) {
	if len(feed.Items) == 0 {
		log.Warn().
			Str("step", "3-1").
			Str("tag", "[fetch rss entries]").
			Msg("rss feed items: len (feed.items) is zero, aborting compare and save")
		return
	}
	sort.Sort(feed)

	oldestPublishTime := feed.Items[0].PublishedParsed
	newestPublishedTime := feed.Items[len(feed.Items)-1].PublishedParsed
	if oldestPublishTime == nil || newestPublishedTime == nil {
		log.Warn().
			Str("step", "3-1").
			Str("tag", "[fetch rss entries]").
			Msg("rss feed items: no published time found, skip this low quality source")
		return
	}

	log.Info().
		Str("step", "3-1").
		Str("tag", "[fetch rss entries]").
		Str("url", source.URL).
		Str("name", source.Name).
		Str("title", feed.Title).
		Str("feed root publish at", feed.Published).
		Time("oldest item publish at", *oldestPublishTime).
		Time("newest item publish at", *newestPublishedTime).
		Int("feed item count", len(feed.Items)).
		Msg("feeds fetched ok")

	// 查询同一来源, 时间范围有重叠的, 已获取的内容
	sameRangeNoteList, err := client.RssNote.Query().
		Where(
			rssnote.HasFromFeedWith(rsssource.IDEQ(source.ID)),
			rssnote.PublishedTimeGTE(*oldestPublishTime),
			rssnote.PublishedTimeLTE(*newestPublishedTime),
		).
		All(ctx)
	if err != nil {
		log.Warn().
			Err(err).
			Str("step", "3-2").
			Str("tag", "[fetch rss entries]").
			Msg("rss feed items: fetch existing notes in specified time range faild")
		return
	}

	sameRangeNoteCount := len(sameRangeNoteList)
	if sameRangeNoteCount == 0 {
		log.Info().
			Str("step", "3-2").
			Str("tag", "[fetch rss entries]").
			Int("feed item count", feed.Len()).
			Msg("no items found at specified time range, just save all new items")
		for _, feedItem := range feed.Items {
			var (
				descMd           = ""
				content_md       = ""
				err        error = nil
			)
			if descMd, err = htmlToMarkdown.ConvertString(feedItem.Description); err != nil {
				log.Err(err).
					Str("step", "3-3").
					Str("tag", "[fetch rss entries]").
					Str("title", feedItem.Title).
					Msg("convert to md failed")
			}
			if content_md, err = htmlToMarkdown.ConvertString(feedItem.Content); err != nil {
				log.Err(err).
					Str("title", feedItem.Title).
					Msg("convert content to md failed")
			}

			links, _ := json.Marshal(feedItem.Links)
			image, _ := json.Marshal(feedItem.Image)
			rssNote, err := client.RssNote.Create().
				SetTitle(feedItem.Title).
				SetDescription(descMd).
				SetDescriptionRaw(feedItem.Description).
				SetDescriptionPlain(mtt.MarkdownToPlainText(descMd)).
				SetContent(content_md).
				SetContentRaw(feedItem.Content).
				SetContentPlain(mtt.MarkdownToPlainText(content_md)).
				SetLink(string(links)).
				SetImageJSON(string(image)).
				SetNillablePublishedTime(feedItem.PublishedParsed).
				SetFetchAt(fetchedTime).
				SetGUID(feedItem.GUID).
				SetFromFeed(source).
				Save(ctx)
			if err != nil {
				log.Err(err).
					Str("step", "3-4").
					Str("tag", "[fetch rss entries]").
					Str("source", source.Name).
					Str("title", feedItem.Title).
					Msg("save note to db failed")
				continue
			} else {
				log.Info().
					Str("step", "3-4").
					Str("tag", "[fetch rss entries]").
					Str("source", source.Name).
					Str("title", rssNote.Title).
					Str("rss guid", rssNote.GUID).
					Int("id", rssNote.ID).
					Msg("📒 save to db ok 😊")
			}
		}
		return
	}

	log.Info().
		Str("step", "3-2").
		Str("tag", "[fetch rss entries]").
		Int("same source overlapped time range note count", len(sameRangeNoteList)).
		Int("feed item count", len(feed.Items)).
		Time("oldest item publish at", *oldestPublishTime).
		Time("newest item publish at", *newestPublishedTime).
		Msg("fetch maybe already push data in db")

	// tech notes: time.Time cannot be used as map keys.
	publishedTimeEntryMap := map[int64][]*core.RssNote{}
	guidEntryMap := map[string]*core.RssNote{}
	titleMap := map[string]*core.RssNote{}
	contentMap := map[string]*core.RssNote{}
	descMap := map[string]*core.RssNote{}
	for _, rssNote := range sameRangeNoteList {
		ptu := rssNote.PublishedTime.Unix()
		publishedTimeEntryMap[ptu] = append(publishedTimeEntryMap[ptu], rssNote)
		if rssNote.GUID != "" {
			if _, exist := guidEntryMap[rssNote.GUID]; exist {
				log.Warn().
					Str("tag", "[fetch rss entries]").
					Str("source", source.Name).
					Str("guid", rssNote.GUID).
					Str("title", rssNote.Title).
					Msg("duplicated guid found, please check rss source, and it is better to remove this source")
			} else {
				guidEntryMap[rssNote.GUID] = rssNote
			}
		}
		if rssNote.Title != "" {
			titleMap[rssNote.Title] = rssNote
		}
		if rssNote.DescriptionRaw != "" {
			contentMap[rssNote.DescriptionRaw] = rssNote
		}
		if rssNote.ContentRaw != "" {
			contentMap[rssNote.ContentRaw] = rssNote
		}
	}

	for _, feedItem := range feed.Items {
		// 同一note判断标准 (当前草案)
		// - 同一来源
		// - guid 如果存在的话, 一致即认为是同一内容
		// - title不为空的话, title 内容 和描述都一致, 判断为同一内容
		if feedItem.GUID != "" {
			if existingNoteInDb, exist := guidEntryMap[feedItem.GUID]; exist && existingNoteInDb != nil {
				log.Debug().
					Str("title new fetched", feedItem.Title).
					Str("title in db", existingNoteInDb.Title).
					Bool("raw content equal?", existingNoteInDb.ContentRaw == feedItem.Content).
					Bool("raw desc equal?", existingNoteInDb.DescriptionRaw == feedItem.Description).
					Msg("item from same source have same guid, stop checking")
				continue
			}
		} else if feedItem.Title != "" {
			if existingNoteInDb, exist := titleMap[feedItem.Title]; exist && existingNoteInDb != nil && existingNoteInDb.ContentRaw == feedItem.Content &&
				existingNoteInDb.DescriptionRaw == feedItem.Description {
				log.Info().
					Str("title new fetched", feedItem.Title).
					Str("guid new fetched", feedItem.GUID).
					Msg("skip saving existing note")
				continue
			}
		} else if feedItem.Content != "" {
			if existingNoteInDb, exist := contentMap[feedItem.Content]; exist && existingNoteInDb != nil {
				log.Info().
					Str("title new fetched", feedItem.Title).
					Str("guid new fetched", feedItem.GUID).
					Msg("compare rss note: content equal")
				continue
			}
		} else if feedItem.Description != "" {
			if existingNoteInDb, exist := descMap[feedItem.Description]; exist && existingNoteInDb != nil {
				log.Info().
					Str("title new fetched", feedItem.Title).
					Str("guid new fetched", feedItem.GUID).
					Msg("compare rss note: desc equal")
				continue
			}
		}

		var (
			descMd          = ""
			contentMd       = ""
			err       error = nil
		)
		if descMd, err = htmlToMarkdown.ConvertString(feedItem.Description); err != nil {
			log.Err(err).
				Str("title", feedItem.Title).
				Msg("convert to md failed")
		}
		if contentMd, err = htmlToMarkdown.ConvertString(feedItem.Content); err != nil {
			log.Err(err).
				Str("title", feedItem.Title).
				Msg("convert content to md failed")
		}

		links, _ := json.Marshal(feedItem.Links)
		image, _ := json.Marshal(feedItem.Image)
		rssNote, err := client.RssNote.Create().
			SetTitle(feedItem.Title).
			SetDescriptionRaw(feedItem.Description).
			SetDescription(descMd).
			SetDescriptionPlain(mtt.MarkdownToPlainText(descMd)).
			SetContentRaw(feedItem.Content).
			SetContent(contentMd).
			SetContentPlain(mtt.MarkdownToPlainText(contentMd)).
			SetLink(string(links)).
			SetImageJSON(string(image)).
			SetNillablePublishedTime(feedItem.PublishedParsed).
			SetFetchAt(fetchedTime).
			SetGUID(feedItem.GUID).
			SetFromFeed(source).
			Save(ctx)
		if err != nil {
			log.Err(err).
				Str("title", feedItem.Title).
				Msg("save note to db failed")
			continue
		} else {
			log.Info().
				Str("step", "3-3").
				Str("tag", "[fetch rss entries]").
				Int("id", rssNote.ID).
				Str("title", rssNote.Title).
				Msg("📒 save to db ok 😊")
		}
	}
}
