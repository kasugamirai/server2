package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"regexp"
	"time"

	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/eve/event"
	"freefrom.space/nobot/eve/user"
	"github.com/nbd-wtf/go-nostr"

	// stdsql "database/sql"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/eve"
)

func main() {
	internal.ConfigZeroLog()
	config := internal.GlobalConfig()
	entDrive, _ := base.OpenEntClientWithPGX(config.DbURL)
	entClient := eve.NewClient(eve.Driver(entDrive))
	defer func() { _ = entClient.Close() }()

	interval := 2 * time.Minute

	// 使用time.Ticker来定时执行parseEvent函数
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 开始定时执行
	// for {
	// 	// 获取当前时间作为开始时间
	// 	startTime := time.Now()
	// 	// 结束时间为当前时间加上1分钟（即结束时间为当前时间之后1分钟）
	// 	endTime := startTime.Add(interval)

	// 	// 调用parseEvent函数来解析事件并存入新表
	if err := processEvent(context.Background(), entClient, time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), time.Now()); err != nil {
		log.Printf("error parsing and storing events: %v", err)
	}

	// 	// 等待下一次定时器事件
	// 	<-ticker.C
	// }
}

func processEvent(ctx context.Context, client *eve.Client, startTime, endTime time.Time) error {
	// Define the page size.
	const pageSize = 100

	for {
		// Get the next page of events.
		events, err := client.Event.
			Query().
			Where(event.KindIn(int64(nostr.KindSetMetadata), int64(nostr.KindContactList))).
			Order(eve.Desc(event.FieldCreatedAt)).
			Limit(pageSize).
			All(ctx)
		if err != nil {
			return err
		}

		// Process each event.
		for _, e := range events {
			switch e.Kind {
			case int64(nostr.KindSetMetadata):
				if err := processSetMetadataEvent(ctx, client, e); err != nil {
					log.Printf("failed to process SetMetadata event: %v", err)
				}
			case int64(nostr.KindContactList):
				if err := processContactListEvent(ctx, client, e); err != nil {
					log.Printf("failed to process ContactList event: %v", err)
				}
			default:
				log.Printf("unexpected event kind: %v", e.Kind)
			}
		}

		// If we got less than pageSize events, we've reached the end.
		if len(events) < pageSize {
			break
		}
	}

	return nil
}

func processSetMetadataEvent(ctx context.Context, client *eve.Client, e *eve.Event) error {
	// Check the kind of the event.
	if e.Kind != int64(nostr.KindSetMetadata) {
		return fmt.Errorf("expected event of kind %v, got %v", nostr.KindSetMetadata, e.Kind)
	}

	// Get the user with the given pubkey, or create a new one if it doesn't exist yet.
	this_user, err := client.User.
		Query().
		Where(user.Pubkey(e.Pubkey)).
		First(ctx)
	if err != nil {
		if !eve.IsNotFound(err) {
			return err
		}

		this_user, err = client.User.
			Create().
			SetPubkey(e.Pubkey).
			SetNpub("").
			SetProfile("").
			Save(ctx)
		if err != nil {
			return err
		}
	}

	// Set the profile of the user from the content of the event.
	this_user, err = client.User.
		UpdateOne(this_user).
		SetProfile(e.Content).
		Save(ctx)
	if err != nil {
		return err
	}

	// Find an existing event linked to the user
	existingEvent, err := client.User.
		Query().
		Where(user.HasOriginalWith(event.ID(e.ID))).
		QueryOriginal().
		Order(eve.Desc(event.FieldCreatedAt)).
		First(ctx)

	// If an existing event is found and the current event is newer
	if err == nil && existingEvent.CreatedAt.Before(e.CreatedAt) {
		// Unlink the old event
		_, err = client.User.
			UpdateOneID(this_user.ID).
			ClearOriginal().
			Save(ctx)
		if err != nil {
			return err
		}

		// Link the new event
		_, err = client.Event.
			UpdateOne(e).
			SetUser(this_user).
			Save(ctx)
		if err != nil {
			return err
		}
	}
	return err
}

// 处理 nostr.KindContactList 类型的 Event 记录
func processContactListEvent(ctx context.Context, client *eve.Client, e *eve.Event) error {
	// Check the kind of the event.
	if e.Kind != int64(nostr.KindContactList) {
		return fmt.Errorf("expected event of kind %v, got %v", nostr.KindContactList, e.Kind)
	}

	// Get the user with the given pubkey, or create a new one if it doesn't exist yet.
	this_user, err := client.User.
		Query().
		Where(user.Pubkey(e.Pubkey)).
		First(ctx)
	if err != nil {
		if !eve.IsNotFound(err) {
			return err
		}

		this_user, err = client.User.
			Create().
			SetPubkey(e.Pubkey).
			SetNpub("").
			SetProfile("").
			Save(ctx)
		if err != nil {
			return err
		}
	}

	// Create a following relationship for each tag.
	for _, tag := range e.Tags {
		if tag[0] == "p" {
			followedUserPubkey, err := hex.DecodeString(tag[1])
			if err != nil {
				return fmt.Errorf("failed to decode pubkey: %v", err)
			}

			followedUser, err := client.User.
				Query().
				Where(user.Pubkey(followedUserPubkey)).
				First(ctx)
			if err != nil {
				// If the followed user doesn't exist yet, skip this tag.
				if eve.IsNotFound(err) {
					followedUser, err = client.User.
						Create().
						SetPubkey(followedUserPubkey).
						SetNpub("").
						SetProfile("").
						Save(ctx)
					if err != nil {
						return err
					}
				}
				return err
			}
			// Create the following relationship.
			_, err = client.User.
				UpdateOne(this_user).
				AddFollowingIDs(followedUser.ID).
				Save(ctx)
			if err != nil {
				return err
			}
		}
	}

	// Link the event to the user.
	_, err = client.Event.
		UpdateOne(e).
		SetUser(this_user).
		Save(ctx)

	return err
}

// 定义解析Tags的函数
func parseTags(tags string) string {
	// 实现解析Tags的逻辑，此处仅为示例
	// 你可以根据Tags的具体格式来解析数据
	return "parsed tags"
}

// 定义解析Content的函数
func parseContent(content string) []string {
	// 正则表达式匹配图片URL
	urlPattern := `https?://\S+\.png`
	re := regexp.MustCompile(urlPattern)
	// 返回匹配的URL数组
	return re.FindAllString(content, -1)
}
