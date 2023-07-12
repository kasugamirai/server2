curl 'https://stats.nostr.band/stats_api?method=stats&options=' \
  -H 'Accept: */*' \
  -H 'curl' \
  --compressed | jq . > stat.json

jq '.relay_stats.user_picks[] | .[].d' < stat.json
