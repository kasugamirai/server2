package api

import (
	"context"

	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/relay"
	"freefrom.space/nobot/core/rsssource"
	"github.com/samber/lo"
)

type RssSourceConfig struct {
	Name   string
	URL    string
	Enable bool
}

var (
	rss_source_list = []RssSourceConfig{
		{Name: "知乎官网RSS", URL: "https://www.zhihu.com/rss", Enable: true},

		// note: 5-25检查时发现上次更新时间是2011年... 瞬间有一种穿越感, 胡锦涛主席 马英九总统
		{Name: "BBC中文网 主页(简体)", URL: "https://www.bbc.com/zhongwen/simp/index.xml"},

		{Name: "纽约时报中文网 国际纵览", URL: "https://cn.nytimes.com/rss/"},
		{Name: "华尔街日报", URL: "https://cn.wsj.com/zh-hans/rss"},
		{Name: "FT中文网每日新闻", URL: "https://www.ftchinese.com/rss/feed"},
		{Name: "FT中文网一周十大热门文章", URL: "https://www.ftchinese.com/rss/hotstoryby7day"},
		{Name: "FT中文网 - 热门用户评论", URL: "https://www.ftchinese.com/rss/hotusercomment"},
		{Name: "日经中文网", URL: "https://cn.nikkei.com/rss.html"},
		{Name: "BBC 两岸三地", URL: "http://www.bbc.co.uk/zhongwen/simp/china/index.xml"},
		{Name: "BBC Chinese - 主页", URL: "https://feeds.bbci.co.uk/zhongwen/simp/rss.xml"},

		{Name: "新闻提要 | NHK WORLD-JAPAN News", URL: "https://rsshub.app/nhk/news/zh"},
		{Name: "财新网", URL: "https://rsshub.app/caixin/article"},
		{Name: "36氪 - 快讯", URL: "https://rsshub.app/36kr/newsflashes", Enable: false},
		{Name: "PR TIMES", URL: "https://prtimes.jp/index.rdf", Enable: true},
		{Name: "CoinPost｜仮想通貨ビットコインニュース・投資情報", URL: "https://coinpost.jp/rss.xml", Enable: true},
		{Name: "coindesk JAPAN | コインデスク・ジャパン", URL: "https://www.coindeskjapan.com/feed/", Enable: true},
		{Name: "BITPRESS（ビットプレス）", URL: "https://bitpress.jp/rss2.xml", Enable: true},
		{Name: "Messari Crypto News Feed", URL: "https://messari.io/rss", Enable: true},
		// {Name: "", URL: "", Enable: true},
		// {Name: "", URL: "", Enable: true},
		// {Name: "", URL: "", Enable: true},
	}
)

func (h *AppHandler) UpdateRssSourceList(ctx context.Context) error {
	err := h.Client.RssSource.CreateBulk(
		lo.Map(rss_source_list, func(value RssSourceConfig, idx int) *core.RssSourceCreate {
			return h.Client.RssSource.Create().
				SetName(value.Name).
				SetEnabled(value.Enable).
				SetURL(value.URL)
		})...,
	).
		OnConflictColumns(rsssource.FieldURL).
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

type RelayConfig struct {
	Name   string
	URL    string
	Enable bool
}

var (
	relayList = []RelayConfig{

		{Name: "", Enable: true, URL: "wss://eden.nostr.land"},
		{Name: "", Enable: true, URL: "wss://freerelay.xyz"},
		{Name: "", Enable: true, URL: "wss://nos.lol"},
		{Name: "", Enable: true, URL: "wss://nostr-pub.wellorder.net"},
		{Name: "", Enable: true, URL: "wss://nostr.oxtr.dev"},
		{Name: "", Enable: true, URL: "wss://offchain.pub"},
		{Name: "", Enable: true, URL: "wss://relay.current.fyi"},
		{Name: "", Enable: true, URL: "wss://relay.damus.io"},
		{Name: "", Enable: true, URL: "wss://relay.snort.social"},

		// 3个无法 连接成功的relay
		{Name: "", Enable: false, URL: "wss://nostr.relayer.se"},
		{Name: "", Enable: false, URL: "wss://relay.nostr.info"},
		{Name: "", Enable: false, URL: "wss://nostr-pub.semisol.dev"},
	}
)

func (h *AppHandler) UpdateRelays(ctx context.Context) error {
	err := h.Client.Relay.CreateBulk(
		lo.Map(relayList, func(value RelayConfig, idx int) *core.RelayCreate {
			return h.Client.Relay.Create().
				SetName(value.Name).
				SetEnable(value.Enable).
				SetURL(value.URL)
		})...,
	).
		OnConflictColumns(relay.FieldURL).
		// DoNothing().
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}
