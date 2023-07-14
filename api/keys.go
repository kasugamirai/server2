package api

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"github.com/rs/zerolog/log"
)

func (h *AppHandler) GenerateKeys(ctx context.Context) error {
	createKeysCount := 2
	for i := 0; i < createKeysCount; i++ {
		secKeyHex := nostr.GeneratePrivateKey()
		secKeyNIP19, err := nip19.EncodePrivateKey(secKeyHex)
		if err != nil {
			return err
		}

		pubKeyHex, err := nostr.GetPublicKey(secKeyHex)
		if err != nil {
			return err
		}
		pubKeyNIP19, err := nip19.EncodePublicKey(pubKeyHex)
		if err != nil {
			return err
		}

		account, err := h.Client.Account.Create().
			SetPublicKeyHex(pubKeyHex).
			SetPrivateKeyHex(secKeyHex).
			SetNsecKey(secKeyNIP19).
			SetNpubKey(pubKeyNIP19).
			SetNotes("created by cli tools at " + time.Now().Format(time.RFC3339)).
			Save(ctx)
		if err != nil {
			return err
		}
		log.Info().
			Str("npub", account.NpubKey).
			Msg("create and save account(key) ok")
	}

	return nil
}

func (h *AppHandler) MirrorRssKeys(ctx context.Context) error {
	rssSourceList, err := h.Client.RssSource.Query().
		// Where(rsssource.EnabledEQ(true)).
		WithMirrorAccount().
		All(ctx)
	if err != nil {
		return err
	}

	_, _ = h.EnsureAndLoadGlobalRelays(ctx, false)

	for _, rs := range rssSourceList {
		if rs.Edges.MirrorAccount == nil {
			log.Info().
				Str("rss", rs.URL).
				Msg("no mirror account found, creating keys")

			secKeyHex := nostr.GeneratePrivateKey()
			secKeyNIP19, err := nip19.EncodePrivateKey(secKeyHex)
			if err != nil {
				log.Err(err).Send()
				continue
			}

			pubKeyHex, err := nostr.GetPublicKey(secKeyHex)
			if err != nil {
				log.Err(err).Send()
				continue
			}
			pubKeyNIP19, err := nip19.EncodePublicKey(pubKeyHex)
			if err != nil {
				log.Err(err).Send()
				continue
			}

			account, err := h.Client.Account.Create().
				SetPublicKeyHex(pubKeyHex).
				SetPrivateKeyHex(secKeyHex).
				SetNsecKey(secKeyNIP19).
				SetNpubKey(pubKeyNIP19).
				SetName(rs.Name).
				SetEnable(rs.Enabled).
				SetNotes("created by cli tools for mirror rss source " + rs.URL).
				Save(ctx)
			if err != nil {
				log.Err(err).Send()
				continue
			}
			err = h.Client.RssSource.UpdateOneID(rs.ID).
				SetMirrorAccount(account).
				Exec(ctx)
			if err != nil {
				log.Err(err).Send()
				continue
			}
			log.Info().
				Str("npub", account.NpubKey).
				Str("rss name", rs.Name).
				Str("rs url", rs.URL).
				Msg("create and save account(key) ok")

			jmetadata, _ := json.Marshal(Metadata{
				Name:        rs.Name,
				DisplayName: rs.Name,
				About:       "[bot] " + rs.Desc,
				Picture:     "",
				NIP05:       "",
				Banner:      "",
				LUD16:       "",
				UserName:    "",
				Website:     "",
			})

			metaEvent := &nostr.Event{
				CreatedAt: nostr.Now(),
				Kind:      nostr.KindSetMetadata,
				Tags:      make(nostr.Tags, 0),
				Content:   string(jmetadata),
			}
			h.PublishEventToGlobalRelayPool(ctx, metaEvent, secKeyHex)
		}
	}

	return nil
}

type Metadata struct {
	Name        string `json:"name,omitempty"`
	About       string `json:"about,omitempty"`
	Picture     string `json:"picture,omitempty"`
	NIP05       string `json:"nip05,omitempty"`
	Banner      string `json:"banner,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	LUD16       string `json:"lud16,omitempty"`
	UserName    string `json:"username,omitempty"`
	Website     string `json:"website,omitempty"`
}
