package api

import (
	"context"
	"time"

	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/relay"
	"freefrom.space/nobot/core/rssnote"
	"freefrom.space/nobot/core/rsssource"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
)

func (h *AppHandler) EnsureAndLoadGlobalRelays(ctx context.Context, isDebug bool) ([]*core.Relay, error) {
	// query all enabled relays
	query := h.Client.Relay.Query().
		Where(
			relay.EnableEQ(true),
		)
	if isDebug {
		query.Where(relay.NameEQ("dev"))
	}
	relayList, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	// ensure all relays. if already connect, nothing happens
	for _, relay := range relayList {
		r, err := globalRelayPool.EnsureRelay(relay.URL)
		if err != nil {
			log.Info().
				Str("relay", relay.URL).
				Msg("ensure relay failed")
		} else {
			log.Info().
				Str("relay", r.URL).
				Msg("ensure relay ok")
		}
	}
	return relayList, nil
}

type (
	QueryNotesOption struct {
		OnlyUnpublished bool
		Source          *core.RssSource
	}
)

// get notes by source,
func (h *AppHandler) GetNotesBySource(ctx context.Context, options *QueryNotesOption) ([]*core.RssNote, error) {
	query := h.Client.RssNote.Query().
		WithFromFeed().
		Where(rssnote.HasFromFeedWith(rsssource.IDEQ(options.Source.ID))).
		Limit(30).
		Order(core.Desc(rssnote.FieldPublishedTime))
	if options.OnlyUnpublished {
		query.Where(rssnote.Not(rssnote.HasPublishHistory()))
	}
	targetNoteList, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return targetNoteList, nil
}

// publish cli entry point
func (h *AppHandler) PublishToNoStr(ctx context.Context) error {
	// 1. select all enabled rss source
	rssSourceList, err := h.Client.RssSource.Query().
		Where(
			rsssource.EnabledEQ(true),
			rsssource.WeightGTE(0),
			rsssource.HasMirrorAccount(),
		).
		WithMirrorAccount().
		Order(core.Desc(rsssource.FieldWeight)).
		All(ctx)
	if err != nil {
		return err
	}
	log.Warn().
		Int("count", len(rssSourceList)).
		Msg("publish rss notes with mirror nostr account to all relay")

	isDebug := false

	// 2. ensure all relays
	relayList, err := h.EnsureAndLoadGlobalRelays(ctx, isDebug)
	if err != nil {
		return err
	}

	// 按顺序 处理各个源
	for _, rssSource := range rssSourceList {
		usingAccount := rssSource.Edges.MirrorAccount
		if usingAccount == nil {
			continue
		}

		// 获取指定源 下的 待发布note
		toBePublishNoteList, err := h.GetNotesBySource(ctx, &QueryNotesOption{
			OnlyUnpublished: true,
			Source:          rssSource,
		})
		if err != nil {
			continue
		}

		log.Warn().
			Str("rss", rssSource.URL).
			Str("name", rssSource.Name).
			Str("pubkey", rssSource.Edges.MirrorAccount.NpubKey).
			Int("count", len(toBePublishNoteList)).
			Msg("😄 发布源 publish rss notes to mirror nostr account")
		secKeyHex := usingAccount.PrivateKeyHex
		publicKeyHex := usingAccount.PublicKeyHex

		// 开始逐条发布notes
		for _, singleNote := range toBePublishNoteList {
			publishTime := time.Now()
			time.Sleep(time.Second * 1)
			publishStatus, err := h.PublishNoteToRelayList(ctx, relayList, secKeyHex, singleNote)
			if err == nil {
				log.Warn().
					Str("note title", singleNote.Title).
					Str("note src name", singleNote.Edges.FromFeed.Name).
					Msg("publish note with account to relays ok")

				// 保存发布历史
				err := WithTx(ctx, h.Client, func(tx *core.Tx) error {
					entryList, err := tx.PublishHistoryEntry.CreateBulk(
						lo.Map(publishStatus.RelayStatus, func(rs RelayStatus, idx int) *core.PublishHistoryEntryCreate {
							return tx.PublishHistoryEntry.Create().
								SetRelayURL(rs.RelayURL).
								SetRelay(rs.Relay).
								SetStatus(rs.Status)
						})...,
					).Save(ctx)
					if err != nil {
						return err
					}
					err = tx.RssNotePublishHistory.Create().
						SetOriginalNote(singleNote).
						SetUsingAccount(usingAccount).
						AddRelayStatus(entryList...).
						SetPublishTime(publishTime).
						SetEventTime(publishStatus.EventCreatedAt).
						SetEventID(publishStatus.EventID).
						SetAuthor(publicKeyHex).
						Exec(ctx)
					if err != nil {
						return err
					}
					return nil
				})
				if err != nil {
					log.Err(err).
						Msg("publish to relay ok but save publish status to db failed")
				}
			} else {
				log.Err(err).Msg("publish to relay list failed")
			}
		}
	}

	return nil
}
