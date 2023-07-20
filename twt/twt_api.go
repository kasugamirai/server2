package twt

import (
	"context"
	"fmt"
	"github.com/carlmjohnson/requests"
	"github.com/rs/zerolog/log"
	"net/http"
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
