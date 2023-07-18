package api

import (
	"context"
	"sync"
	"time"

	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/account"
	"freefrom.space/nobot/core/rssnote"
	"freefrom.space/nobot/core/rsssource"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog/log"
)

var (
	globalRelayPool    *nostr.SimplePool = nostr.NewSimplePool(context.Background())
	globalFailedRelays sync.Map          = sync.Map{}
)

type (
	RelayStatus struct {
		RelayURL string
		Status   string
		Relay    *core.Relay
	}
	PublishStatus struct {
		EventCreatedAt time.Time
		EventID        string
		AuthorPubKey   string
		RelayStatus    []RelayStatus
	}
)

// ensure relay and publish
func PublishSignedEventToRelay(ctx context.Context, relayURL string, event *nostr.Event) (nostr.Status, error) {
	relay, err := globalRelayPool.EnsureRelay(relayURL)
	if err != nil {
		return nostr.PublishStatusFailed, err
	}
	if status, err := relay.Publish(ctx, *event); err != nil {
		return nostr.PublishStatusFailed, err
	} else {
		return status, nil
	}
}

// ensure relay, sign and publish
func PublishUnsignedEventToRelay(ctx context.Context, relayURL string, event *nostr.Event, secKeyHex string) (nostr.Status, error) {
	relay, err := globalRelayPool.EnsureRelay(relayURL)
	if err != nil {
		return nostr.PublishStatusFailed, err
	}
	if err := event.Sign(secKeyHex); err != nil {
		return nostr.PublishStatusFailed, err
	}
	if status, err := relay.Publish(ctx, *event); err != nil {
		return nostr.PublishStatusFailed, err
	} else {
		return status, nil
	}
}

func MaxS(s string) string {
	if len(s) > 64 {
		return s[:64]
	} else {
		return s
	}
}

func (h *AppHandler) PublishNoteToRelayList(ctx context.Context,
	targetRelayList []*core.Relay,
	secKeyHex string, note *core.RssNote) (*PublishStatus, error) {

	// 1. ensure target relays are connected
	for _, relay := range targetRelayList {
		// skip relays connect failed
		if _, existInMap := globalFailedRelays.Load(relay.URL); existInMap {
			continue
		}
		_, err := globalRelayPool.EnsureRelay(relay.URL)
		if err != nil {
			globalFailedRelays.Store(relay.URL, true)
			log.Err(err).Str("relay", relay.URL).Msg("ensure relay failed")
		}
	}

	// 2. convert rss note to nostr note with args
	cnt := note.Title
	// rssPublishTime := note.PublishedTime.Format(time.DateTime)
	if note.ContentPlain != "" {
		// cnt += "\n" + rssPublishTime + "\n" + note.ContentPlain
		cnt += "\n" + note.ContentPlain
	} else if note.DescriptionPlain != "" {
		// cnt += "\n" + rssPublishTime + "\n" + note.DescriptionPlain
		//cnt += "\n" + note.DescriptionPlain
		cnt = note.DescriptionPlain
	}

	//if note.Link != "" {
	//	var linkList []string
	//	err := json.Unmarshal(([]byte)(note.Link), &linkList)
	//	if err == nil && len(linkList) > 0 {
	//		cnt += "\n\n" + linkList[0]
	//	}
	//}

	// 3. build TextNote event
	nostrPublishTime := nostr.Now()
	event := nostr.Event{
		// PubKeyset by Sign() using privatekey
		CreatedAt: nostrPublishTime,
		Kind:      nostr.KindTextNote,
		// Tags:      nostr.Tags{nostr.Tag{"app", "rss-mirror", "ver 0.1"}},
		Tags:    nostr.Tags{},
		Content: cnt,
	}
	if err := event.Sign(secKeyHex); err != nil {
		return nil, err
	}

	log.Info().
		Str("note id", event.ID).
		Str("event content", MaxS(event.Content)).
		Str("title", note.Title).
		Int("target relay count", len(targetRelayList)).
		Msg("publish one note to relay list")

	// 遍历pool中所有的relay, 只发布到目标relay list中的
	timeOutCtx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	publishStatus := PublishStatus{
		EventCreatedAt: event.CreatedAt.Time(),
		EventID:        event.ID,
		AuthorPubKey:   event.PubKey,
		RelayStatus:    make([]RelayStatus, len(targetRelayList)),
		// 参考下面的链接,说是按照语言规范,如果提前分配好slice的长度,然后并发访问时按照下标访问
		// 不需要 mutex, 也能保证没有 data race
	}
	var waitGroup sync.WaitGroup
	// https://klotzandrew.com/blog/concurrent_writing_to_slices_in_go
	for i, targetRelay := range targetRelayList {
		waitGroup.Add(1)
		go func(targetRelay *core.Relay, idx int) {
			if relay, inGlobalRelayPool := globalRelayPool.Relays[targetRelay.URL]; inGlobalRelayPool {
				if status, err := relay.Publish(timeOutCtx, event); err == nil {
					log.Info().Str("relay", targetRelay.URL).Str("status", status.String()).Msg("publish event to relay ok")
					publishStatus.RelayStatus[idx] = RelayStatus{
						RelayURL: targetRelay.URL,
						Status:   status.String(),
						Relay:    targetRelay,
					}
				} else {
					log.Info().Str("relay", targetRelay.URL).Str("status", status.String()).Msg("publish event to relay failed")
					publishStatus.RelayStatus[idx] = RelayStatus{
						RelayURL: targetRelay.URL,
						Status:   "publish failed: " + err.Error(),
						Relay:    targetRelay,
					}
				}

			} else {
				log.Info().Str("relay", targetRelay.URL).Msg("skip publish note to relays which failed to connect")
				publishStatus.RelayStatus[idx] = RelayStatus{
					RelayURL: targetRelay.URL,
					Status:   "ensure relay failed",
					Relay:    targetRelay,
				}
			}
			waitGroup.Done()
		}(targetRelay, i)
	}
	waitGroup.Wait()

	return &publishStatus, nil
}

// publish generic nostr event
func (h *AppHandler) PublishEventToGlobalRelayPool(ctx context.Context, event *nostr.Event,
	secKeyHex string) (*PublishStatus, error) {
	if err := event.Sign(secKeyHex); err != nil {
		return nil, err
	}

	publishStatus := PublishStatus{
		EventCreatedAt: event.CreatedAt.Time(),
		EventID:        event.ID,
		AuthorPubKey:   event.PubKey,
	}

	timeOutCtx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	for relayURL, relay := range globalRelayPool.Relays {
		if status, err := relay.Publish(timeOutCtx, *event); err == nil {
			log.Info().
				Str("relay", relayURL).
				Str("status", status.String()).
				Msg("publish event to relay ok")
			publishStatus.RelayStatus = append(publishStatus.RelayStatus, RelayStatus{
				RelayURL: relayURL,
				Status:   status.String(),
			})
		} else {
			log.Info().
				Str("relay", relayURL).
				Str("status", status.String()).
				Msg("publish event to relay failed")
			publishStatus.RelayStatus = append(publishStatus.RelayStatus, RelayStatus{
				RelayURL: relayURL,
				Status:   "publish failed: " + err.Error(),
			})
		}
	}
	return &publishStatus, nil
}

// list published notes
func (h *AppHandler) ListPublishedNotes(ctx context.Context) error {
	lastThreeNoteList, err := h.Client.RssNote.Query().
		Where(rssnote.HasFromFeedWith(rsssource.IDEQ(34359738368))).
		WithPublishHistory(func(rnphq *core.RssNotePublishHistoryQuery) {
			rnphq.WithRelayStatus()
			rnphq.WithUsingAccount()
		}).
		Order(core.Desc(rssnote.FieldID)).
		Limit(3).
		All(ctx)
	if err != nil {
		return err
	}
	for _, note := range lastThreeNoteList {
		log.Info().
			Str("title", note.Title).
			Msg("note")
		for _, publishHistory := range note.Edges.PublishHistory {

			deleteEvent := nostr.Event{
				CreatedAt: nostr.Now(),
				Kind:      nostr.KindDeletion,
				Tags:      nostr.Tags{nostr.Tag{"e", *publishHistory.EventID}},
				Content:   "deleted by author",
			}
			log.Info().
				Str("publish time", publishHistory.PublishTime.String()).
				Str("note", publishHistory.Notes).
				Str("event id", *publishHistory.EventID).
				Msg("delete text note event")

			if err := deleteEvent.Sign(publishHistory.Edges.UsingAccount.PrivateKeyHex); err == nil {
				for relayIdx, relayStatus := range publishHistory.Edges.RelayStatus {
					if relayStatus.Status == "sent" || relayStatus.Status == "success" {
						status, err := PublishSignedEventToRelay(ctx, *relayStatus.RelayURL, &deleteEvent)
						if err == nil {
							log.Info().
								Int("relay idx", relayIdx).
								Str("relay", *relayStatus.RelayURL).
								Str("status", status.String()).
								Msg("delete from relay ok")
						}
					}
				}
			}
		}
	}

	return nil
}

// save following list entry point
func (h *AppHandler) SaveFollowingList(ctx context.Context) error {
	allAccountList, err := h.Client.Account.Query().
		Where(account.EnableEQ(true)).
		Order(core.Desc(account.FieldID)).
		All(ctx)
	if err != nil {
		return err
	}
	var tags nostr.Tags
	for _, account := range allAccountList {
		tag := nostr.Tag{"p", account.PublicKeyHex, "", account.Name}
		tags = append(tags, tag)
	}

	contactListEvent := &nostr.Event{
		CreatedAt: nostr.Now(),
		Kind:      nostr.KindContactList,
		Tags:      tags,
		Content:   "",
	}

	// nsec1yhpm78k75ytuv0gm46t2lw22587skqdvp7xz9xdjvwpcj50u58psezu2kc
	noNameKeyHex := "25c3bf1edea117c63d1bae96afb94aa1fd0b01ac0f8c2299b263838951fca1c3"

	relayList, err := h.EnsureAndLoadGlobalRelays(ctx, false)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	if err := contactListEvent.Sign(noNameKeyHex); err == nil {
		for i, relay := range relayList {
			wg.Add(1)
			go func(relay *core.Relay, idx int) {
				PublishSignedEventToRelay(ctx, relay.URL, contactListEvent)
				// log.Info().Str("e", contactListEvent.String()).Send()
				wg.Done()

			}(relay, i)
		}
		wg.Wait()
	}

	return nil
}
