package twt

import (
	"context"
	"encoding/json"
	"fmt"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/twitternote"
	"freefrom.space/nobot/core/twitterprofile"
	"github.com/carlmjohnson/requests"
	"github.com/go-faster/errors"
	twitterscraper "github.com/n0madic/twitter-scraper"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
	"math/rand"
	"net/http"
	"os"
	"time"
)

const (
	authHeaderKey = "authorization"
	auth          = "Bearer AAAAAAAAAAAAAAAAAAAAAFQODgEAAAAAVHTp76lzh3rFzcHbmHVvQxYYpTw%3DckAlMINMjmCwxUcaXbAN4XqJVdgMJaHqNOFgPMK0zN1qLqLQCF"

	apiRoot = "https://api.twitter.com"

	graphql = apiRoot + "/graphql/"

	graphUser                 = graphql + "u7wQyGi6oExe8_TRWGMq4Q/UserResultByScreenNameQuery"
	graphUserById             = graphql + "oPppcargziU1uDQHAUmH-A/UserResultByIdQuery"
	graphUserTweets           = graphql + "3JNH4e9dq1BifLxAa3UMWg/UserWithProfileTweetsQueryV2"
	graphUserTweetsAndReplies = graphql + "8IS8MaO-2EN6GZZZb8jF0g/UserWithProfileTweetsAndRepliesQueryV2"
	graphUserMedia            = graphql + "PDfFf8hGeJvUCiTyWtw4wQ/MediaTimelineV2"
	graphTweet                = graphql + "83h5UyHZ9wEKBVzALX8R_g/ConversationTimelineV2"
	graphTweetResult          = graphql + "sITyJdhRPpvpEjg4waUmTA/TweetResultByIdQuery"
	graphSearchTimeline       = graphql + "gkjsKepM6gl_HmFWoWKfgg/SearchTimeline"
	graphListById             = graphql + "iTpgCtbdxrsJfyx0cFjHqg/ListByRestId"
	graphListBySlug           = graphql + "-kmqNvm5Y-cVrfvBy6docg/ListBySlug"
	graphListMembers          = graphql + "P4NpVZDqUD_7MEM84L-8nw/ListMembers"
	graphListTweets           = graphql + "BbGLL1ZfMibdFNWlk7a0Pw/ListTimeline"
)

const (
	features = `{
"android_graphql_skip_api_media_color_palette": false,
"blue_business_profile_image_shape_enabled": false,
"creator_subscriptions_subscription_count_enabled": false,
"creator_subscriptions_tweet_preview_api_enabled": true,
"freedom_of_speech_not_reach_fetch_enabled": false,
"graphql_is_translatable_rweb_tweet_is_translatable_enabled": false,
"hidden_profile_likes_enabled": false,
"highlights_tweets_tab_ui_enabled": false,
"interactive_text_enabled": false,
"longform_notetweets_consumption_enabled": true,
"longform_notetweets_inline_media_enabled": false,
"longform_notetweets_richtext_consumption_enabled": true,
"longform_notetweets_rich_text_read_enabled": false,
"responsive_web_edit_tweet_api_enabled": false,
"responsive_web_enhance_cards_enabled": false,
"responsive_web_graphql_exclude_directive_enabled": true,
"responsive_web_graphql_skip_user_profile_image_extensions_enabled": false,
"responsive_web_graphql_timeline_navigation_enabled": false,
"responsive_web_media_download_video_enabled": false,
"responsive_web_text_conversations_enabled": false,
"responsive_web_twitter_article_tweet_consumption_enabled": false,
"responsive_web_twitter_blue_verified_badge_is_enabled": true,
"rweb_lists_timeline_redesign_enabled": true,
"spaces_2022_h2_clipping": true,
"spaces_2022_h2_spaces_communities": true,
"standardized_nudges_misinfo": false,
"subscriptions_verification_info_enabled": true,
"subscriptions_verification_info_reason_enabled": true,
"subscriptions_verification_info_verified_since_enabled": true,
"super_follow_badge_privacy_enabled": false,
"super_follow_exclusive_tweet_notifications_enabled": false,
"super_follow_tweet_api_enabled": false,
"super_follow_user_api_enabled": false,
"tweet_awards_web_tipping_enabled": false,
"tweet_with_visibility_results_prefer_gql_limited_actions_policy_enabled": false,
"tweetypie_unmention_optimization_enabled": false,
"unified_cards_ad_metadata_container_dynamic_card_content_query_enabled": false,
"verified_phone_label_enabled": false,
"vibe_api_enabled": false,
"view_counts_everywhere_api_enabled": false
}`
)

func TwtUserName() error {
	ctx := context.Background()

	myClient := *http.DefaultClient
	myClient.Jar = requests.NewCookieJar()

	var resp string
	err := requests.URL(graphUser).
		Client(&myClient).
		Transport(requests.Record(nil, "rr")).
		Header(authHeaderKey, auth).
		Header("connection", "keep-alive").
		Header("content-type", "application/json").
		Header("x-twitter-active-user", "yes").
		Header("authority", "api.twitter.com").
		//Header("accept-encoding", "gzip").
		Header("accept", "*/*").
		Header("DNT", "1").
		Header("accept-language", "en-US,en;q=0.9").
		Param("variables", `{ "rest_id": "cloudwu", "screen_name":"cloudwu", "count": 30 }`).
		//Param("variables", `{ "rest_id": "davidxifeng", "screen_name":"davidxifeng", "count": 30 }`).
		Param("features", features).
		CheckStatus(http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusBadRequest).
		ToString(&resp).
		Fetch(ctx)
	if err != nil {
		log.Err(err).Msg("fetch err")
	}

	//log.Info().Str("resp", resp).Msg("ok")
	fmt.Println(resp)
	return nil
}

func LoginWithPredefined() (*twitterscraper.Scraper, error) {

	cookieFile := "cookies.json"
	scraper := twitterscraper.New()
	//scraper.UpdateTransport(func(transport http.RoundTripper) http.RoundTripper {
	//	return requests.Record(transport, "twt_rr")
	//})

	f, err := os.Open(cookieFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Info().Msg("cookies file not found, login & save cookie")

			username := os.Getenv("TWITTER_USERNAME")
			password := os.Getenv("TWITTER_PASSWORD")
			email := os.Getenv("TWITTER_EMAIL")
			err := scraper.Login(username, password, email)
			if err != nil {
				return nil, err
			}
			log.Info().Bool("logged in ok", scraper.IsLoggedIn()).Msg("login ok")
			cookies := scraper.GetCookies()
			if cookies != nil {
				js, _ := json.Marshal(cookies)
				f, _ := os.Create(cookieFile)
				_, err = f.Write(js)
				if err != nil {
					log.Warn().
						Err(err).
						Msg("write cookies json failed")
					return nil, err
				}
			} else {
				return nil, err
			}
		} else {
			return nil, err
		}
	} else {
		var cookies []*http.Cookie
		_ = json.NewDecoder(f).Decode(&cookies)
		scraper.SetCookies(cookies)
	}
	if !scraper.IsLoggedIn() {
		return nil, err
	}
	log.Info().Msg("login ok")
	scraper.WithDelay(3)
	//scraper.WithReplies(true)
	return scraper, nil
}

func FetchProfileToLocal(dbClient *core.Client,
	scraper *twitterscraper.Scraper, twtUserName string) error {
	profile, err := scraper.GetProfile(twtUserName)
	if err != nil {
		return err
	}
	log.Info().
		Str("name", profile.Name).
		Str("url", profile.URL).
		Interface("p", profile).
		Msg("profile")

	rawYamlStr, err := yaml.Marshal(profile)
	if err != nil {
		return err
	}

	ctx := context.Background()

	profileCreator := dbClient.TwitterProfile.Create().
		SetRawYaml(string(rawYamlStr)).
		SetUserName(profile.Username).
		SetName(profile.Name).
		SetUserID(profile.UserID).
		SetAvatar(profile.Avatar).
		SetBanner(profile.Banner).
		SetBiography(profile.Biography).
		SetBirthday(profile.Birthday).
		SetFollowersCount(profile.FollowersCount).
		SetFollowingCount(profile.FollowingCount).
		SetFriendsCount(profile.FriendsCount).
		SetListedCount(profile.ListedCount).
		SetLikesCount(profile.LikesCount).
		SetTwitterCount(profile.TweetsCount).
		SetNillableJoinedTime(profile.Joined).
		SetLocation(profile.Location).
		SetURL(profile.URL).
		SetWebsite(profile.Website)

	if len(profile.PinnedTweetIDs) > 0 {
		profileCreator.SetPinnedNoteID(profile.PinnedTweetIDs[0])
	}

	dbProfileID, err := profileCreator.
		OnConflictColumns(twitterprofile.FieldUserID).
		UpdateNewValues().
		ID(ctx)
	// upsert方法由于没有读db, 其结果是不确定的,所以没有返回完整对象的save方法. (create有)

	if err != nil {
		return err
	}

	log.Info().
		Str("username", twtUserName).
		Int("db id", dbProfileID).
		Msg("save to db ok")

	_ = dbClient.TwitterFetchHistory.Create().
		SetFetchType("profile").
		SetFetchAt(time.Now()).
		SetContent(string(rawYamlStr)).
		SetItemID(profile.UserID).
		SetName(profile.Name).
		Exec(ctx)

	return nil
}

func FetchTwitterToLocal(dbClient *core.Client,
	scraper *twitterscraper.Scraper, twtUserName string, maxTweets int) error {

	ctx := context.Background()
	i := 0

	fetchedTime := time.Now()

	var thisFetchedNoteIDList []string

	for note := range scraper.GetTweets(ctx, twtUserName, maxTweets) {
		if note.Error != nil {
			log.Err(note.Error).Msg("get tweets failed")
			return note.Error
		}
		rawYamlStr, err := yaml.Marshal(note)
		if err != nil {
			return err
		}

		thisFetchedNoteIDList = append(thisFetchedNoteIDList, note.ID)

		i += 1
		log.Info().
			Str("id", note.ID).
			Str("text", note.Text).
			Str("name", note.Name).
			Int("count", i).
			Bool("has retweeted ?", note.RetweetedStatus != nil).
			Bool("has quoted ?", note.QuotedStatus != nil).
			Bool("has in_reply_to ?", note.InReplyToStatus != nil).
			Int("thread len", len(note.Thread)).
			Time("post at", note.TimeParsed).
			Msg("[new twitter]")

		noteCreator := dbClient.TwitterNote.Create().
			SetID(note.ID).
			SetFetchedAt(fetchedTime).
			SetRawYaml(string(rawYamlStr)).
			SetUserID(note.UserID).
			SetUserName(note.Username).
			SetText(note.Text).
			SetConversationID(note.ConversationID).
			SetPermanentURL(note.PermanentURL).
			SetIsPin(note.IsPin).
			SetIsReply(note.IsReply).
			SetIsRetweet(note.IsRetweet).
			SetRetweetedStatusID(note.RetweetedStatusID).
			SetPostAt(note.TimeParsed).
			SetReplyTo(note.InReplyToStatusID).
			SetSensitiveContent(note.SensitiveContent).
			SetLikes(note.Likes).
			SetViews(note.Views).
			SetRetweets(note.Retweets).
			SetReplies(note.Replies).
			SetUrls(note.URLs).
			SetHTMLText(note.HTML).
			SetHashTags(note.Hashtags)

		var photoIDList []string
		var photoURLList []string
		for _, photo := range note.Photos {
			photoIDList = append(photoIDList, photo.ID)
			photoURLList = append(photoURLList, photo.URL)
		}
		noteCreator.SetPhotoIds(photoIDList).
			SetPhotoUrls(photoURLList)

		var videoIDList []string
		var videoPreviewList []string
		var videoURLList []string
		for _, video := range note.Videos {
			videoIDList = append(videoIDList, video.ID)
			videoURLList = append(videoURLList, video.URL)
			videoPreviewList = append(videoPreviewList, video.URL)
		}
		noteCreator.SetVideoID(videoIDList).
			SetVideoPreview(videoPreviewList).
			SetVideoUrls(videoURLList)

		var mentionID []string
		var mentionName []string
		var mentionUserName []string
		for _, mention := range note.Mentions {
			mentionID = append(mentionID, mention.ID)
			mentionName = append(mentionName, mention.Name)
			mentionUserName = append(mentionUserName, mention.Username)
		}
		noteCreator.SetMentionID(mentionID).
			SetMentionName(mentionName).
			SetMentionUsername(mentionUserName)

		err = noteCreator.OnConflictColumns(twitternote.FieldID).
			UpdateNewValues().
			Update(func(upsert *core.TwitterNoteUpsert) {
				//upsert.ClearFetchedAt()
				upsert.SetIgnore(twitternote.FieldFetchedAt)
			}).
			Exec(ctx)
		if err != nil {
			return err
		}

		minSleep := 300
		maxSleep := 1000
		sleepTime := rand.Intn(maxSleep-minSleep+1) + minSleep
		time.Sleep(time.Millisecond * time.Duration(sleepTime))
	}

	newCount, err := dbClient.TwitterNote.Query().
		Where(twitternote.IDIn(thisFetchedNoteIDList...),
			twitternote.FetchedAtEQ(fetchedTime)).
		Count(context.Background())
	if err != nil {
		return err
	}
	log.Info().
		Int("new note count", newCount).
		Msg("fetch status")

	return nil
}
